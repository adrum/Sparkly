import { IconBell, IconBellOff } from '@tabler/icons-react';
import { AppIcon } from '@/components/sparkly/app-icon';
import { BuildList } from '@/components/sparkly/build-list';
import { PlatformBadge } from '@/components/sparkly/platform-badge';
import { formatRelative } from '@/lib/sparkly';
import { index } from '@/routes/catalog';
import { destroy, store } from '@/routes/catalog/watch';
import { Head, router } from '@inertiajs/react';
import {
  Alert,
  Button,
  Card,
  Group,
  Select,
  Stack,
  Tabs,
  Text,
} from '@mantine/core';
import { useState } from 'react';

export default function CatalogShow({
  app,
  devices,
}: {
  app: App.Data.Sparkly.ApplicationData;
  devices: App.Data.Sparkly.DeviceData[];
}) {
  const feeds = app.feeds ?? [];

  /**
   * Device feeds first — a tester opening this page on a phone wants the
   * builds they can actually install, not the simulator ones.
   */
  const ordered = [...feeds].sort((a, b) =>
    a.variant === b.variant ? 0 : a.variant === 'device' ? -1 : 1,
  );

  const [feedKind, setFeedKind] = useState(ordered[0]?.kind ?? '');
  const [deviceId, setDeviceId] = useState<string | null>(
    devices[0] ? String(devices[0].id) : null,
  );

  const active = ordered.find((feed) => feed.kind === feedKind) ?? ordered[0];

  function toggleWatch() {
    if (app.isWatched) {
      router.delete(destroy.url(app.slug), { preserveScroll: true });
    } else {
      router.post(store.url(app.slug), {}, { preserveScroll: true });
    }
  }

  return (
    <>
      <Head title={app.name} />

      <div className="mx-auto w-full max-w-4xl p-4">
        <Group wrap="nowrap" gap="md" align="flex-start" mb="lg">
          <AppIcon name={app.name} iconUrl={app.iconUrl} size={64} />

          <div className="min-w-0 flex-1">
            <Text fz="xl" fw={700} truncate>
              {app.name}
            </Text>
            {app.description && (
              <Text size="sm" c="dimmed">
                {app.description}
              </Text>
            )}
            <Text size="xs" c="dimmed" mt={4}>
              {app.bundleId ?? app.slug} · updated{' '}
              {formatRelative(app.latestBuildAt)}
            </Text>
          </div>

          <Button
            variant={app.isWatched ? 'light' : 'default'}
            onClick={toggleWatch}
            leftSection={
              app.isWatched ? (
                <IconBell className="size-3.5" />
              ) : (
                <IconBellOff className="size-3.5" />
              )
            }
          >
            {app.isWatched ? 'Watching' : 'Watch'}
          </Button>
        </Group>

        {devices.length > 1 && (
          <Select
            label="Installing to"
            description="Which of your devices this install is recorded against."
            data={devices.map((device) => ({
              value: String(device.id),
              label: device.name,
            }))}
            value={deviceId}
            onChange={setDeviceId}
            mb="md"
            maw={280}
          />
        )}

        {ordered.length === 0 ? (
          <Card withBorder radius="md" padding="lg">
            <Text c="dimmed">This app has no feeds yet.</Text>
          </Card>
        ) : (
          <Tabs
            value={active?.kind}
            onChange={(value) =>
              setFeedKind((value ?? '') as App.Enums.FeedKind)
            }
          >
            <Tabs.List mb="md">
              {ordered.map((feed) => (
                <Tabs.Tab key={feed.kind} value={feed.kind}>
                  <Group gap="xs" wrap="nowrap">
                    <span>{feed.label}</span>
                    <Text size="xs" c="dimmed">
                      {feed.buildCount}
                    </Text>
                  </Group>
                </Tabs.Tab>
              ))}
            </Tabs.List>

            {ordered.map((feed) => (
              <Tabs.Panel key={feed.kind} value={feed.kind}>
                <Stack gap="md">
                  <Group gap="sm">
                    <PlatformBadge
                      platform={feed.platform}
                      variant={feed.variant}
                    />
                    <Text size="xs" c="dimmed">
                      {feed.filename} · synced{' '}
                      {formatRelative(feed.lastSyncedAt)}
                    </Text>
                  </Group>

                  {feed.variant === 'simulator' && (
                    <Alert color="gray" variant="light">
                      These builds run on a{' '}
                      {feed.platform === 'ios' ? 'simulator' : 'emulator'} and
                      install from the Sparkly macOS app, not from here.
                    </Alert>
                  )}

                  <BuildList
                    builds={feed.builds ?? []}
                    deviceId={deviceId ? Number(deviceId) : null}
                  />
                </Stack>
              </Tabs.Panel>
            ))}
          </Tabs>
        )}
      </div>
    </>
  );
}

CatalogShow.layout = {
  breadcrumbs: [{ title: 'Builds', href: index() }],
};
