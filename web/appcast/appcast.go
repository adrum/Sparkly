// Package appcast reads Sparkle 2 appcasts, unchanged from upstream: every
// sparkle: element means what sparkle-project.org documents. Sparkly's own
// additions live in the sparkly: namespace, which is accepted alongside it.
package appcast

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"app/models"
)

const (
	sparkleNS = "http://www.andymatuschak.org/xml-namespaces/sparkle"
	sparklyNS = "https://austindrummond.com/xml-namespaces/sparkly"
)

// ErrInvalid wraps every reason a document isn't a usable appcast.
var ErrInvalid = errors.New("invalid appcast")

type Feed struct {
	Title       *string
	Link        *string
	Description *string
	Items       []Item
}

type Item struct {
	GUID             *string
	Title            *string
	Version          string
	ShortVersion     *string
	Channel          *string
	BundleID         *string
	MinimumOSVersion *string
	ReleaseNotes     *string
	ReleaseNotesURL  *string
	PublishedAt      *time.Time
	EnclosureURL     string
	EnclosureLength  *int64
	// Artifact is what the enclosure's extension declares, or the feed's
	// expected artifact when it declares nothing.
	Artifact models.ArtifactType
	// DeclaredArtifact is false when the URL carries no extension Sparkly
	// knows, which is "unstated" rather than "wrong"...
	DeclaredArtifact bool
	EdSignature      *string
	Raw              map[string]any
}

// VersionSort is sparkle:version as a number, the sort key the spec fixes.
// A non-numeric version has none and sorts last rather than being rejected.
func (i Item) VersionSort() *int64 {
	if i.Version == "" || strings.Trim(i.Version, "0123456789") != "" {
		return nil
	}

	n, err := strconv.ParseInt(i.Version, 10, 64)
	if err != nil {
		return nil
	}

	return &n
}

// Fingerprint is the item's identity within its feed: the publisher's guid,
// or else version plus enclosure, so a re-upload under a new URL with the
// same guid updates the build instead of duplicating it.
func (i Item) Fingerprint() string {
	source := i.Version + "|" + i.EnclosureURL
	if i.GUID != nil {
		source = *i.GUID
	}

	sum := sha256.Sum256([]byte(source))

	return hex.EncodeToString(sum[:])
}

// Parse reads an appcast published to the given feed. Items without an
// enclosure URL or a version are skipped: nothing could install them.
func Parse(data []byte, kind models.FeedKind) (Feed, error) {
	root, err := decode(data)
	if err != nil {
		return Feed{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}

	channel := root.child("", "channel")
	if channel == nil {
		return Feed{}, fmt.Errorf("%w: no <channel> element", ErrInvalid)
	}

	feed := Feed{
		Title:       channel.childText("", "title"),
		Link:        channel.childText("", "link"),
		Description: channel.childText("", "description"),
	}

	for _, node := range channel.children {
		if node.name.Space != "" || node.name.Local != "item" {
			continue
		}
		if item, ok := parseItem(node, kind); ok {
			feed.Items = append(feed.Items, item)
		}
	}

	return feed, nil
}

func parseItem(item *node, kind models.FeedKind) (Item, bool) {
	enclosure := item.child("", "enclosure")
	if enclosure == nil {
		return Item{}, false
	}

	url := enclosure.attr("", "url")
	if url == nil {
		return Item{}, false
	}

	version := first(enclosure.attr(sparkleNS, "version"), item.childText(sparkleNS, "version"))
	if version == nil {
		return Item{}, false
	}

	parsed := Item{
		GUID:             item.childText("", "guid"),
		Title:            item.childText("", "title"),
		Version:          *version,
		ShortVersion:     first(enclosure.attr(sparkleNS, "shortVersionString"), item.childText(sparkleNS, "shortVersionString")),
		Channel:          item.childText(sparkleNS, "channel"),
		BundleID:         first(item.childText(sparkleNS, "bundleIdentifier"), item.childText(sparklyNS, "bundleIdentifier")),
		MinimumOSVersion: first(item.childText(sparkleNS, "minimumSystemVersion"), item.childText(sparklyNS, "minimumAndroidVersion"), item.childText(sparkleNS, "minimumAndroidVersion")),
		ReleaseNotes:     item.childText("", "description"),
		ReleaseNotesURL:  item.childText(sparkleNS, "releaseNotesLink"),
		PublishedAt:      parseDate(item.childText("", "pubDate")),
		EnclosureURL:     *url,
		EdSignature:      enclosure.attr(sparkleNS, "edSignature"),
		Raw:              item.toMap(),
	}

	if length := enclosure.attr("", "length"); length != nil {
		if n, err := strconv.ParseInt(*length, 10, 64); err == nil {
			parsed.EnclosureLength = &n
		}
	}

	parsed.Artifact, parsed.DeclaredArtifact = models.ArtifactFromPath(*url)
	if !parsed.DeclaredArtifact {
		parsed.Artifact = kind.ExpectedArtifact()
	}

	return parsed, true
}

var dateLayouts = []string{
	time.RFC1123Z,
	time.RFC1123,
	"Mon, 2 Jan 2006 15:04:05 -0700",
	"Mon, 2 Jan 2006 15:04:05 MST",
	"2 Jan 2006 15:04:05 -0700",
	time.RFC3339,
}

func parseDate(value *string) *time.Time {
	if value == nil {
		return nil
	}

	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, *value); err == nil {
			utc := t.UTC()
			return &utc
		}
	}

	return nil
}

func first(values ...*string) *string {
	for _, value := range values {
		if value != nil {
			return value
		}
	}

	return nil
}

type node struct {
	name     xml.Name
	attrs    []xml.Attr
	text     strings.Builder
	children []*node
}

// decode builds an element tree. encoding/xml never fetches external
// entities, so a feed we read but don't author can't make us send requests...
func decode(data []byte) (*node, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true

	var stack []*node
	var root *node

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}

		switch t := token.(type) {
		case xml.StartElement:
			n := &node{name: t.Name, attrs: t.Attr}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, n)
			} else if root == nil {
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text.Write(t)
			}
		}
	}

	if root == nil {
		return nil, errors.New("the document is empty")
	}
	if len(stack) > 0 {
		return nil, fmt.Errorf("<%s> is never closed", stack[len(stack)-1].name.Local)
	}

	return root, nil
}

func (n *node) child(space, local string) *node {
	for _, c := range n.children {
		if c.name.Space == space && c.name.Local == local {
			return c
		}
	}

	return nil
}

func (n *node) childText(space, local string) *string {
	c := n.child(space, local)
	if c == nil {
		return nil
	}

	return nonEmpty(c.text.String())
}

func (n *node) attr(space, local string) *string {
	for _, a := range n.attrs {
		if a.Name.Space == space && a.Name.Local == local {
			return nonEmpty(a.Value)
		}
	}

	return nil
}

// toMap flattens an element so nothing a publisher sent is lost: namespaced
// children under a sparkle: or sparkly: prefix, attributes under @...
func (n *node) toMap() map[string]any {
	result := map[string]any{}

	for _, a := range n.attrs {
		if a.Name.Space == "xmlns" || a.Name.Local == "xmlns" {
			continue
		}
		result["@"+prefixed(a.Name)] = a.Value
	}

	for _, c := range n.children {
		key := prefixed(c.name)
		if len(c.children) > 0 || len(c.attrs) > 0 {
			result[key] = c.toMap()
			continue
		}
		result[key] = strings.TrimSpace(c.text.String())
	}

	return result
}

func prefixed(name xml.Name) string {
	switch name.Space {
	case sparkleNS:
		return "sparkle:" + name.Local
	case sparklyNS:
		return "sparkly:" + name.Local
	default:
		return name.Local
	}
}

func nonEmpty(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
