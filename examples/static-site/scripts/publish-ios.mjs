#!/usr/bin/env node
// Publishes one ad-hoc/development .ipa into the site, in Sparkley's layout:
//
//   <root>/apps/<slug>/appcast-device.xml               one <item> per build, newest first
//   <root>/apps/<slug>/app/<Name>-<short>-<build>.ipa
//   <root>/apps/<slug>/app/<Name>-<short>-<build>.plist  itms-services manifest
//   <root>/apps/<slug>/app.json, icon.png               written once if missing
//
// Version, build, bundle id and minimum iOS come from the IPA's own Info.plist.
// The manifest needs absolute https URLs, so the public base URL is required.
//
//   node scripts/publish-ios.mjs MyApp.ipa --slug my-app --base-url https://apps.example.com
//     [--notes notes.md|notes.html] [--channel beta] [--icon icon.png]
//     [--name "MyApp"] [--description "..."] [--root public] [--force]
//
// --base-url defaults to $APPS_PUBLIC_URL. A build number that isn't higher
// than the newest one already in the feed is refused (--force replaces it).
// macOS only: reads the plist with unzip + plutil.

import { execFileSync } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { basename, join, resolve } from "node:path";
import { parseArgs } from "node:util";

const { values: opts, positionals } = parseArgs({
  allowPositionals: true,
  options: {
    slug: { type: "string" },
    "base-url": { type: "string" },
    notes: { type: "string" },
    channel: { type: "string" },
    icon: { type: "string" },
    name: { type: "string" },
    description: { type: "string" },
    root: { type: "string", default: "public" },
    force: { type: "boolean", default: false },
  },
});

const fail = (message) => {
  console.error(`publish-ios: ${message}`);
  process.exit(1);
};

const ipa = positionals[0] && resolve(positionals[0]);
if (!ipa || !existsSync(ipa)) fail("pass the path to an .ipa");
const slug = opts.slug ?? fail("--slug is required (the app's folder name; keep it stable)");
if (!/^[a-z0-9][a-z0-9.-]*$/.test(slug)) fail(`--slug "${slug}" should be lowercase letters, digits, dots and hyphens`);
const baseUrl = (opts["base-url"] ?? process.env.APPS_PUBLIC_URL ?? fail("--base-url or APPS_PUBLIC_URL is required")).replace(/\/+$/, "");
if (!baseUrl.startsWith("https://")) console.warn("publish-ios: warning: iOS only installs over https; the manifest will point at " + baseUrl);

// Info.plist from Payload/<App>.app/Info.plist, as JSON.
function readInfo(file) {
  const listing = execFileSync("unzip", ["-Z1", file], { encoding: "utf8" });
  const entry = listing.split("\n").find((line) => /^Payload\/[^/]+\.app\/Info\.plist$/.test(line));
  if (!entry) fail(`${basename(file)} has no Payload/*.app/Info.plist — is it an iOS .ipa?`);
  const raw = execFileSync("unzip", ["-p", file, entry], { maxBuffer: 16 << 20 });
  const json = execFileSync("plutil", ["-convert", "json", "-o", "-", "--", "-"], { input: raw, encoding: "utf8" });
  return JSON.parse(json);
}

const info = readInfo(ipa);
const bundleId = info.CFBundleIdentifier ?? fail("Info.plist has no CFBundleIdentifier");
const build = String(info.CFBundleVersion ?? fail("Info.plist has no CFBundleVersion"));
const short = String(info.CFBundleShortVersionString ?? build);
const minOS = info.MinimumOSVersion;
const appName = opts.name ?? info.CFBundleDisplayName ?? info.CFBundleName ?? slug;
const fileBase = `${appName.replace(/[^A-Za-z0-9]+/g, "")}-${short}-${build}`.replace(/[^A-Za-z0-9.-]/g, "");

const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&apos;" }[c]));

const appDir = join(resolve(opts.root), "apps", slug);
const buildsDir = join(appDir, "app");
const feedFile = join(appDir, "appcast-device.xml");
mkdirSync(buildsDir, { recursive: true });

// Existing feed: refuse a build that wouldn't sort first, unless --force.
let feed = existsSync(feedFile) ? readFileSync(feedFile, "utf8") : null;
const guid = `${slug}-ios-device-${build}`;
if (feed) {
  const builds = [...feed.matchAll(/<sparkle:version>\s*([^<\s]+)\s*<\/sparkle:version>/g)].map((m) => Number(m[1]));
  const newest = Math.max(-Infinity, ...builds.filter((n) => !isNaN(n)));
  if (Number(build) <= newest && !opts.force) {
    fail(`build ${build} is not higher than ${newest}, the newest in ${slug}/appcast-device.xml. ` +
      "Bump CFBundleVersion, or pass --force to replace an existing build.");
  }
  // --force: drop an item with the same guid so the build isn't listed twice.
  feed = feed.replace(new RegExp(`\\s*<item>(?:(?!</item>)[\\s\\S])*?<guid[^>]*>${guid.replace(/[.]/g, "\\.")}</guid>[\\s\\S]*?</item>`), "");
}

// Release notes: .html as is, anything else as Markdown-ish text.
function notesHtml(file) {
  if (!file) return "";
  const text = readFileSync(file, "utf8").trim();
  if (/\.html?$/i.test(file)) return text;
  const lines = text.split("\n");
  let html = "";
  let list = false;
  for (const line of lines) {
    const item = line.match(/^\s*[-*]\s+(.*)$/);
    if (item && !list) { html += "<ul>"; list = true; }
    if (!item && list) { html += "</ul>"; list = false; }
    const inline = (s) => esc(s).replace(/`([^`]+)`/g, "<code>$1</code>").replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>");
    if (item) html += `<li>${inline(item[1])}</li>`;
    else if (/^#+\s/.test(line)) html += `<h3>${inline(line.replace(/^#+\s*/, ""))}</h3>`;
    else if (line.trim()) html += `<p>${inline(line)}</p>`;
  }
  if (list) html += "</ul>";
  return html;
}

// Copy the build and write its manifest.
const ipaName = `${fileBase}.ipa`;
copyFileSync(ipa, join(buildsDir, ipaName));
const iconFile = opts.icon ? resolve(opts.icon) : null;
if (iconFile && !existsSync(join(appDir, "icon.png"))) copyFileSync(iconFile, join(appDir, "icon.png"));
const hasIcon = existsSync(join(appDir, "icon.png"));
const appUrl = `${baseUrl}/apps/${slug}`;

const imageAssets = hasIcon
  ? ["display-image", "full-size-image"].map((kind) => `
				<dict>
					<key>kind</key>
					<string>${kind}</string>
					<key>url</key>
					<string>${esc(`${appUrl}/icon.png`)}</string>
				</dict>`).join("")
  : "";
writeFileSync(join(buildsDir, `${fileBase}.plist`), `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>items</key>
	<array>
		<dict>
			<key>assets</key>
			<array>
				<dict>
					<key>kind</key>
					<string>software-package</string>
					<key>url</key>
					<string>${esc(`${appUrl}/app/${ipaName}`)}</string>
				</dict>${imageAssets}
			</array>
			<key>metadata</key>
			<dict>
				<key>bundle-identifier</key>
				<string>${esc(bundleId)}</string>
				<key>bundle-version</key>
				<string>${esc(short)}</string>
				<key>kind</key>
				<string>software</string>
				<key>title</key>
				<string>${esc(appName)}</string>
			</dict>
		</dict>
	</array>
</dict>
</plist>
`);

// The feed item; enclosure relative to the app folder (Sparkley's preference).
const notes = notesHtml(opts.notes);
const item = `
    <item>
      <title>${esc(`${appName} ${short} (${build})`)}</title>
      <guid isPermaLink="false">${esc(guid)}</guid>
      <pubDate>${new Date().toUTCString().replace("GMT", "+0000")}</pubDate>
      <sparkle:version>${esc(build)}</sparkle:version>
      <sparkle:shortVersionString>${esc(short)}</sparkle:shortVersionString>
      <sparkle:bundleIdentifier>${esc(bundleId)}</sparkle:bundleIdentifier>${minOS ? `
      <sparkle:minimumSystemVersion>${esc(minOS)}</sparkle:minimumSystemVersion>` : ""}${opts.channel ? `
      <sparkle:channel>${esc(opts.channel)}</sparkle:channel>` : ""}${notes ? `
      <description><![CDATA[${notes.replace(/]]>/g, "]]]]><![CDATA[>")}]]></description>` : ""}
      <enclosure url="app/${esc(ipaName)}" length="${statSync(join(buildsDir, ipaName)).size}" type="application/octet-stream" />
    </item>
`;

if (!feed) {
  feed = `<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
  <channel>
    <title>${esc(appName)}</title>
    <link>${esc(`${appUrl}/appcast-device.xml`)}</link>
    <description>${esc(`Ad-hoc builds of ${appName} for registered iPhones and iPads.`)}</description>
    <language>en</language>
  </channel>
</rss>
`;
}
// Newest first: insert before the first existing item, else before </channel>.
feed = feed.includes("<item>")
  ? feed.replace(/(\s*)<item>/, `${item.trimEnd()}\n$1<item>`)
  : feed.replace(/\s*<\/channel>/, `${item.trimEnd()}\n  </channel>`);
writeFileSync(feedFile, feed);

if (!existsSync(join(appDir, "app.json"))) {
  const meta = { name: appName, bundle_id: bundleId };
  if (opts.description) meta.description = opts.description;
  writeFileSync(join(appDir, "app.json"), JSON.stringify(meta, null, 2) + "\n");
}

console.log(`published ${appName} ${short} (${build}) → ${appDir}`);
console.log(`  install: itms-services://?action=download-manifest&url=${encodeURIComponent(`${appUrl}/app/${fileBase}.plist`)}`);
