package appcast_test

import (
	"errors"
	"testing"

	"app/appcast"
	"app/models"
)

func feed(items string) []byte {
	return []byte(`<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle" xmlns:sparkly="https://austindrummond.com/xml-namespaces/sparkly">
  <channel>
    <title>MyApp</title>
    <link>https://builds.example.com/myapp</link>
    ` + items + `
  </channel>
</rss>`)
}

func parse(t *testing.T, items string, kind models.FeedKind) appcast.Feed {
	t.Helper()

	parsed, err := appcast.Parse(feed(items), kind)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

func TestParsesASparkleAppcast(t *testing.T) {
	parsed := parse(t, `
    <item>
      <title>Version 1.2.3 (456)</title>
      <guid isPermaLink="false">myapp-456</guid>
      <pubDate>Wed, 15 Jan 2025 10:30:00 +0000</pubDate>
      <sparkle:version>456</sparkle:version>
      <sparkle:shortVersionString>1.2.3</sparkle:shortVersionString>
      <sparkle:bundleIdentifier>com.example.myapp</sparkle:bundleIdentifier>
      <sparkle:minimumSystemVersion>17.0</sparkle:minimumSystemVersion>
      <sparkle:channel>beta</sparkle:channel>
      <description><![CDATA[<ul><li>New feature X</li></ul>]]></description>
      <enclosure url="https://builds.example.com/myapp/MyApp-1.2.3.ipa" length="45000000"
                 type="application/octet-stream" sparkle:edSignature="SIGNATURE" />
    </item>`, models.IOSDevice)

	if *parsed.Title != "MyApp" || len(parsed.Items) != 1 {
		t.Fatalf("title %q, %d items", *parsed.Title, len(parsed.Items))
	}

	item := parsed.Items[0]
	checks := map[string][2]string{
		"version":        {item.Version, "456"},
		"short version":  {*item.ShortVersion, "1.2.3"},
		"guid":           {*item.GUID, "myapp-456"},
		"bundle id":      {*item.BundleID, "com.example.myapp"},
		"minimum OS":     {*item.MinimumOSVersion, "17.0"},
		"channel":        {*item.Channel, "beta"},
		"release notes":  {*item.ReleaseNotes, "<ul><li>New feature X</li></ul>"},
		"signature":      {*item.EdSignature, "SIGNATURE"},
		"artifact":       {string(item.Artifact), string(models.IPA)},
		"published date": {item.PublishedAt.Format("2006-01-02 15:04"), "2025-01-15 10:30"},
	}
	for name, check := range checks {
		if check[0] != check[1] {
			t.Errorf("%s: got %q, want %q", name, check[0], check[1])
		}
	}
	if *item.EnclosureLength != 45000000 {
		t.Errorf("length: got %d", *item.EnclosureLength)
	}
}

func TestReadsTheVersionFromTheEnclosureWhenTheItemHasNone(t *testing.T) {
	item := parse(t, `<item><enclosure url="app.zip" sparkle:version="99" sparkle:shortVersionString="1.0.0" /></item>`, models.IOSSimulator).Items[0]

	if item.Version != "99" || *item.ShortVersion != "1.0.0" {
		t.Errorf("got %q / %q", item.Version, *item.ShortVersion)
	}
}

func TestPrefersTheEnclosureVersionOverTheItemVersion(t *testing.T) {
	item := parse(t, `<item><sparkle:version>1</sparkle:version><enclosure url="app.zip" sparkle:version="2" /></item>`, models.IOSSimulator).Items[0]

	if item.Version != "2" {
		t.Errorf("got %q", item.Version)
	}
}

func TestSkipsItemsWithNoEnclosureOrNoVersion(t *testing.T) {
	parsed := parse(t, `
    <item><title>No enclosure</title><sparkle:version>1</sparkle:version></item>
    <item><title>No version</title><enclosure url="app.zip" /></item>
    <item><sparkle:version>3</sparkle:version><enclosure url="ok.zip" /></item>`, models.IOSSimulator)

	if len(parsed.Items) != 1 || parsed.Items[0].Version != "3" {
		t.Errorf("got %+v", parsed.Items)
	}
}

func TestFallsBackToTheFeedsArtifactForUnknownExtensions(t *testing.T) {
	item := parse(t, `<item><sparkle:version>1</sparkle:version><enclosure url="https://example.com/download?id=7" /></item>`, models.AndroidDevice).Items[0]

	if item.Artifact != models.APK || item.DeclaredArtifact {
		t.Errorf("got %q, declared %v", item.Artifact, item.DeclaredArtifact)
	}
}

func TestReadsSparklysOwnNamespace(t *testing.T) {
	item := parse(t, `
    <item>
      <sparkle:version>7</sparkle:version>
      <sparkly:bundleIdentifier>com.example.android</sparkly:bundleIdentifier>
      <sparkly:minimumAndroidVersion>26</sparkly:minimumAndroidVersion>
      <enclosure url="app.apk" />
    </item>`, models.AndroidDevice).Items[0]

	if *item.BundleID != "com.example.android" || *item.MinimumOSVersion != "26" {
		t.Errorf("got %q / %q", *item.BundleID, *item.MinimumOSVersion)
	}
}

func TestKeepsUnrecognizedElementsInTheRawPayload(t *testing.T) {
	item := parse(t, `
    <item>
      <sparkle:version>1</sparkle:version>
      <buildUrl>https://ci.example.com/jobs/42</buildUrl>
      <enclosure url="app.ipa" />
    </item>`, models.IOSDevice).Items[0]

	if item.Raw["buildUrl"] != "https://ci.example.com/jobs/42" {
		t.Errorf("buildUrl: got %v", item.Raw["buildUrl"])
	}
	if item.Raw["sparkle:version"] != "1" {
		t.Errorf("sparkle:version: got %v", item.Raw["sparkle:version"])
	}
}

func TestRejectsMalformedXML(t *testing.T) {
	for name, doc := range map[string]string{
		"unclosed":   "<rss><channel><item>",
		"no channel": "<rss></rss>",
		"empty":      "",
	} {
		if _, err := appcast.Parse([]byte(doc), models.IOSSimulator); !errors.Is(err, appcast.ErrInvalid) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestGivesItemsAStableFingerprint(t *testing.T) {
	fingerprint := func(guid string) string {
		return parse(t, `<item><guid>`+guid+`</guid><sparkle:version>1</sparkle:version><enclosure url="app.ipa" /></item>`, models.IOSDevice).Items[0].Fingerprint()
	}

	if fingerprint("a") != fingerprint("a") || fingerprint("a") == fingerprint("b") {
		t.Error("fingerprints should follow the guid")
	}
}

func TestSortsByNumericVersionOnly(t *testing.T) {
	numeric := appcast.Item{Version: "42"}
	if got := numeric.VersionSort(); got == nil || *got != 42 {
		t.Errorf("42: got %v", got)
	}

	for _, version := range []string{"1.2.3", "beta", ""} {
		if got := (appcast.Item{Version: version}).VersionSort(); got != nil {
			t.Errorf("%q: got %d, want none", version, *got)
		}
	}
}
