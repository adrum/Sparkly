type Platform = App.Enums.Platform;
type BuildVariant = App.Enums.BuildVariant;
type ArtifactType = App.Enums.ArtifactType;

export function formatBytes(bytes: number | null): string {
  if (bytes === null || bytes <= 0) {
    return '—';
  }

  const units = ['B', 'KB', 'MB', 'GB'];
  let value = bytes;
  let unit = 0;

  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit += 1;
  }

  return `${value.toFixed(value >= 10 || unit === 0 ? 0 : 1)} ${units[unit]}`;
}

export function formatDate(value: string | null): string {
  if (!value) {
    return '—';
  }

  return new Date(value).toLocaleString(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  });
}

/**
 * Coarse "3 days ago" phrasing. Good enough for build ages, and avoids
 * pulling in a formatting library for six branches.
 */
export function formatRelative(value: string | null): string {
  if (!value) {
    return 'never';
  }

  const seconds = (Date.now() - new Date(value).getTime()) / 1000;

  if (seconds < 60) return 'just now';
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`;
  if (seconds < 86_400) return `${Math.floor(seconds / 3600)}h ago`;
  if (seconds < 2_592_000) return `${Math.floor(seconds / 86_400)}d ago`;

  return new Date(value).toLocaleDateString(undefined, {
    dateStyle: 'medium',
  });
}

export const platformLabels: Record<Platform, string> = {
  ios: 'iOS',
  android: 'Android',
};

export const variantLabels: Record<BuildVariant, string> = {
  simulator: 'Simulator',
  device: 'Device',
};

export const artifactLabels: Record<ArtifactType, string> = {
  app_zip: '.app.zip',
  ipa: '.ipa',
  apk: '.apk',
  aab: '.aab',
};

/**
 * The visiting device, as far as the user agent will admit. Only used to warn
 * a tester off a build their OS is too old for.
 */
export function detectDevice(): {
  platform: Platform | null;
  version: string | null;
} {
  if (typeof navigator === 'undefined') {
    return { platform: null, version: null };
  }

  const ua = navigator.userAgent;

  const ios = ua.match(/(?:iPhone|iPad|iPod).*?OS (\d+)[._](\d+)/);

  if (ios) {
    return { platform: 'ios', version: `${ios[1]}.${ios[2]}` };
  }

  // iPadOS Safari asks for desktop sites by default and says it's a Mac. A
  // Mac has no touch screen, though, and Safari's version tracks iPadOS's.
  if (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1) {
    const safari = ua.match(/Version\/(\d+)\.(\d+)/);

    return {
      platform: 'ios',
      version: safari ? `${safari[1]}.${safari[2]}` : null,
    };
  }

  const android = ua.match(/Android (\d+(?:\.\d+)?)/);

  if (android) {
    return { platform: 'android', version: android[1] };
  }

  return { platform: null, version: null };
}

/** Numeric comparison of dotted version strings. */
export function compareVersions(a: string, b: string): number {
  const left = a.split('.').map((part) => Number.parseInt(part, 10) || 0);
  const right = b.split('.').map((part) => Number.parseInt(part, 10) || 0);

  for (let i = 0; i < Math.max(left.length, right.length); i += 1) {
    const diff = (left[i] ?? 0) - (right[i] ?? 0);

    if (diff !== 0) {
      return diff;
    }
  }

  return 0;
}

/**
 * Why a build cannot be installed from a phone, phrased for the tester rather
 * than for us.
 *
 * The OS check is iOS-only on purpose: on Android `minimumSystemVersion`
 * carries an API level, which is not comparable to the release version the
 * user agent reports.
 */
export function notInstallableReason(
  build: Pick<
    App.Data.Sparkly.BuildData,
    'variant' | 'artifactType' | 'platform' | 'minimumOsVersion'
  >,
): string | null {
  if (build.variant === 'simulator') {
    return build.platform === 'ios'
      ? 'Simulator build — install it from the Sparkly macOS app.'
      : 'Emulator build — install it from the Sparkly macOS app.';
  }

  if (build.artifactType === 'aab') {
    return 'App bundles are not directly installable. Download and use bundletool.';
  }

  const device = detectDevice();

  if (
    build.platform === 'ios' &&
    device.platform === 'ios' &&
    device.version &&
    build.minimumOsVersion &&
    compareVersions(device.version, build.minimumOsVersion) < 0
  ) {
    return `Needs iOS ${build.minimumOsVersion}; this device is on ${device.version}.`;
  }

  return null;
}
