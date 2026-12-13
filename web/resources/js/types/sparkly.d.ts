// The props the Go handlers send, shaped by support/present.
declare namespace App {
  namespace Data {
    /** The Go paginator's JSON: one flat object, Laravel's classic shape. */
    export type PaginatedData<T> = {
      current_page: number;
      data: T[];
      first_page_url: string;
      from: number | null;
      last_page: number;
      last_page_url: string;
      next_page_url: string | null;
      path: string;
      per_page: number;
      prev_page_url: string | null;
      to: number | null;
      total: number;
    };
    namespace Sparkly {
      export type AppFeedData = {
        id: number;
        kind: App.Enums.FeedKind;
        label: string;
        filename: string;
        platform: App.Enums.Platform;
        variant: App.Enums.BuildVariant;
        title: string | null;
        buildCount: number;
        lastSyncedAt: string | null;
        syncError: string | null;
        itemErrors: {
          version: string;
          reason: string;
        }[];
        builds: App.Data.Sparkly.BuildData[];
      };
      export type ApplicationData = {
        id: number;
        slug: string;
        name: string;
        bundleId: string | null;
        description: string | null;
        iconUrl: string | null;
        isHidden: boolean;
        platforms: App.Enums.Platform[];
        buildCount: number;
        latestBuildAt: string | null;
        lastSyncedAt: string | null;
        syncError: string | null;
        feeds: App.Data.Sparkly.AppFeedData[] | null;
        isWatched: boolean;
      };
      export type BuildData = {
        id: number;
        version: string;
        shortVersion: string | null;
        displayVersion: string;
        title: string | null;
        channel: string | null;
        bundleId: string | null;
        minimumOsVersion: string | null;
        releaseNotes: string | null;
        releaseNotesUrl: string | null;
        publishedAt: string | null;
        firstSeenAt: string | null;
        sizeBytes: number | null;
        artifactType: App.Enums.ArtifactType;
        platform: App.Enums.Platform;
        variant: App.Enums.BuildVariant;
        feedKind: App.Enums.FeedKind;
        feedLabel: string;
        isInstallable: boolean;
        isSigned: boolean;
        enclosureUrl: string | null;
        enclosureKey: string | null;
      };
      export type DeviceData = {
        id: number;
        name: string;
        platform: App.Enums.Platform;
        udid: string | null;
        model: string | null;
        osVersion: string | null;
        lastSeenAt: string | null;
        hasPushSubscription: boolean;
        enrolledAt: string | null;
        appleRegisteredAt: string | null;
        appleRegistrationError: string | null;
        ownerName: string | null;
        ownerEmail: string | null;
      };
      export type InstallEventData = {
        id: number;
        appSlug: string | null;
        appName: string | null;
        buildVersion: string | null;
        status: App.Enums.InstallStatus;
        source: string;
        userName: string | null;
        deviceName: string | null;
        error: string | null;
        createdAt: string;
      };
    }
  }
  namespace Enums {
    export type ArtifactType = 'app_zip' | 'ipa' | 'apk' | 'aab';
    export type BuildVariant = 'simulator' | 'device';
    export type FeedKind =
      | 'ios_simulator'
      | 'ios_device'
      | 'android_emulator'
      | 'android_device'
      | 'android_aab';
    export type FlashToastType = 'success' | 'info' | 'warning' | 'error';
    export type InstallStatus =
      | 'requested'
      | 'downloaded'
      | 'rejected'
      | 'failed';
    export type Platform = 'ios' | 'android';
    export type UserType = 'user' | 'admin';
  }
}
