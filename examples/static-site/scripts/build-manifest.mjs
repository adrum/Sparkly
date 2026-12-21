#!/usr/bin/env node
// Scans <root>/apps/<slug>/ for feeds and writes <root>/apps/apps.json, the
// list the page reads. Publishers only drop files into their own folder; run
// this after any publish (locally, or in CI against a synced bucket).
//
// A folder is an app when it holds at least one of these feeds. All are plain
// Sparkle 2 appcasts; the filename says what the enclosures are (Sparkly's
// convention, see Sparkly's SPEC.md "Artifacts"):
//
//   appcast.xml                   Mac app (Sparkle), or iOS Simulator (Sparkly) — see below
//   appcast-device.xml            iOS device, ad-hoc .ipa, installable over the air
//   appcast-android.xml           Android device .apk
//   appcast-android-emulator.xml  Android emulator .apk
//   appcast-android-aab.xml       Android bundle .aab, download only
//
// appcast.xml is a Mac app unless the folder also has a Sparkly feed, or
// app.json sets "platform": "ios" — then it's the iOS Simulator feed.
//
// Optional, beside the feeds:
//   app.json                { name, bundle_id, description, platform, order }
//   icon.png | icon@2x.png | icon.webp   list icon, first match wins
//   index.html              a details page (e.g. Ursa's download page)
//   app/*-latest.dmg        first-install download for a Mac app
//
// Also writes <root>/sparkly-index.json for the Sparkly apps when given
// --base-url (or $APPS_PUBLIC_URL), the site's public https address, and the
// same file as sparkley-index.json, the name clients from before the rename
// look for. This script is that index's only writer; see writeSparklyIndex.
//
// Usage: node scripts/build-manifest.mjs [root=public] [--watch]
//          [--base-url https://…] [--title "Builds"] [--enroll-url https://…]
//   --enroll-url  a Sparkly web service's /devices/enroll page (or
//            $APPS_ENROLL_URL), published as deviceEnrollmentURL so clients
//            offer "Register this device". A static site can't receive the
//            callback itself.
//   --watch  rebuild whenever anything under <root>/apps changes (a local
//            dev worker; the site itself is plain static files)

import { existsSync, readdirSync, readFileSync, statSync, watch, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { parseArgs } from "node:util";

const { values: opts, positionals } = parseArgs({
  allowPositionals: true,
  options: {
    watch: { type: "boolean", default: false },
    "base-url": { type: "string" },
    title: { type: "string" },
    "enroll-url": { type: "string" },
  },
});
const watching = opts.watch;
const root = resolve(positionals[0] ?? "public");
const appsDir = join(root, "apps");
const out = join(appsDir, "apps.json");
const sparklyOut = join(root, "sparkly-index.json");
const legacySparklyOut = join(root, "sparkley-index.json");
// Sparkly decodes index URLs with plain URL(string:), so they must be absolute.
const baseUrl = (opts["base-url"] ?? process.env.APPS_PUBLIC_URL)?.replace(/\/+$/, "");

const SPARKLY_FEEDS = {
  "appcast-device.xml": { kind: "ios-device", platform: "ios" },
  "appcast-android.xml": { kind: "android-device", platform: "android" },
  "appcast-android-emulator.xml": { kind: "android-emulator", platform: "android" },
  "appcast-android-aab.xml": { kind: "android-bundle", platform: "android" },
};
const ICONS = ["icon.png", "icon@2x.png", "icon.webp"];

function readJson(file) {
  try {
    return JSON.parse(readFileSync(file, "utf8"));
  } catch (error) {
    console.warn(`ignoring ${file}: ${error.message}`);
    return {};
  }
}

function build() {
  const apps = [];
  for (const slug of readdirSync(appsDir).sort()) {
    const dir = join(appsDir, slug);
    if (!statSync(dir).isDirectory()) continue;
    const files = new Set(readdirSync(dir));

    const feeds = [];
    for (const [file, info] of Object.entries(SPARKLY_FEEDS)) {
      if (files.has(file)) feeds.push({ ...info, url: `${slug}/${file}` });
    }
    const meta = files.has("app.json") ? readJson(join(dir, "app.json")) : {};
    if (files.has("appcast.xml")) {
      const simulator = feeds.length > 0 || meta.platform === "ios";
      feeds.unshift(
        simulator
          ? { kind: "ios-simulator", platform: "ios", url: `${slug}/appcast.xml` }
          : { kind: "mac", platform: "macos", url: `${slug}/appcast.xml` },
      );
    }
    if (feeds.length === 0) continue;

    const app = {
      slug,
      platform: meta.platform ?? feeds[0].platform,
      feeds,
    };
    for (const key of ["name", "description", "bundle_id", "order"]) {
      if (meta[key] !== undefined) app[key] = meta[key];
    }
    const icon = ICONS.find((name) => files.has(name));
    if (icon) app.icon = `${slug}/${icon}`;
    if (files.has("index.html")) app.page = `${slug}/index.html`;
    if (existsSync(join(dir, "app"))) {
      const dmg = readdirSync(join(dir, "app")).find((name) => /-latest\.dmg$/i.test(name));
      if (dmg) app.installer = `${slug}/app/${dmg}`;
    }
    apps.push(app);
  }

  writeFileSync(out, JSON.stringify({ generated: new Date().toISOString(), apps }, null, 2) + "\n");
  console.log(`wrote ${out} (${apps.length} app${apps.length === 1 ? "" : "s"})`);

  if (baseUrl) writeSparklyIndex(apps);
  else console.warn("skipping sparkly-index.json: pass --base-url (or set APPS_PUBLIC_URL)");
}

// The newest build's bundle id in a feed: highest numeric sparkle:version,
// reading sparkle:bundleIdentifier (Sparkly matches only the upstream sparkle: prefix).
function feedBundleId(file) {
  let xml;
  try {
    xml = readFileSync(file, "utf8");
  } catch {
    return undefined;
  }
  let best;
  for (const [item] of xml.matchAll(/<item>[\s\S]*?<\/item>/g)) {
    const version = Number(item.match(/<sparkle:version>\s*([^<\s]+)/)?.[1]);
    const id = item.match(/<sparkle:bundleIdentifier>\s*([^<\s]+)/)?.[1];
    if (id && (!best || version > best.version)) best = { version: isNaN(version) ? -Infinity : version, id };
  }
  return best?.id;
}

// sparkly-index.json, the Sparkly Mac app's index schema (Sparkly SPEC.md,
// "Generated index"). One entry per (platform, app); Sparkly knows only ios and
// android, and an unknown platform fails the whole decode, so Mac apps are left out.
// id is the real bundle identifier (Sparkly launches with it), never the slug.
function writeSparklyIndex(apps) {
  const abs = (path) => `${baseUrl}/apps/${path}`;
  const entries = [];
  for (const app of apps) {
    for (const platform of ["ios", "android"]) {
      const feeds = app.feeds.filter((feed) => feed.platform === platform);
      // appcastURL: the simulator/emulator feed; deviceAppcastURL: hardware.
      const desktop = feeds.find((f) => f.kind === "ios-simulator" || f.kind === "android-emulator");
      const device = feeds.find((f) => f.kind === "ios-device" || f.kind === "android-device");
      if (!desktop && !device) continue;

      const id = [device, desktop].map((f) => f && feedBundleId(join(appsDir, f.url))).find(Boolean)
        ?? app.bundle_id;
      if (!id) console.warn(`sparkly-index: ${app.slug} (${platform}) has no bundle id; using the slug, so Sparkly can't launch it`);

      const entry = {
        id: id ?? app.slug,
        slug: app.slug,
        name: app.name ?? app.slug,
        icon: app.icon ? abs(app.icon) : null,
        platform,
      };
      if (desktop) entry.appcastURL = abs(desktop.url);
      if (device) entry.deviceAppcastURL = abs(device.url);
      entries.push(entry);
    }
  }
  const index = { version: 1, title: opts.title ?? "Builds" };
  const enrollUrl = opts["enroll-url"] ?? process.env.APPS_ENROLL_URL;
  if (enrollUrl) index.deviceEnrollmentURL = enrollUrl;
  index.apps = entries;
  const json = JSON.stringify(index, null, 2) + "\n";
  writeFileSync(sparklyOut, json);
  writeFileSync(legacySparklyOut, json);
  console.log(`wrote ${sparklyOut} (${entries.length} entr${entries.length === 1 ? "y" : "ies"})`);
}

build();

if (watching) {
  // A publish writes many files in a burst; rebuild once it settles.
  let timer;
  watch(appsDir, { recursive: true }, (_event, file) => {
    if (file === "apps.json") return;
    clearTimeout(timer);
    timer = setTimeout(() => {
      try {
        build();
      } catch (error) {
        console.error(`rebuild failed: ${error.message}`);
      }
    }, 500);
  });
  console.log(`watching ${appsDir}`);
}
