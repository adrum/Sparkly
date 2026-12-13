import {
  IconAlertTriangle,
  IconEyeOff,
  IconRefresh,
} from '@tabler/icons-react';
import Heading from '@/components/heading';
import { AppIcon } from '@/components/sparkly/app-icon';
import { PlatformBadge } from '@/components/sparkly/platform-badge';
import { formatRelative } from '@/lib/sparkly';
import { index, show } from '@/routes/admin/apps';
import { sync } from '@/routes/admin';
import { Head, Link, router } from '@inertiajs/react';
import { Badge, Button, Card, Code, Group, Stack, Text } from '@mantine/core';

export default function AdminApps({
  apps,
  disk,
  prefix,
}: {
  apps: App.Data.Sparkly.ApplicationData[];
  disk: string;
  prefix: string;
}) {
  return (
    <>
      <Head title="Apps" />

      <div className="mx-auto w-full max-w-5xl p-4">
        <Group justify="space-between" align="flex-start" mb="lg">
          <Heading
            title="Apps"
            description="Everything published to the build disk."
          />

          <Button
            variant="light"
            onClick={() =>
              router.post(sync.url(), {}, { preserveScroll: true })
            }
            leftSection={<IconRefresh className="size-3.5" />}
          >
            Sync now
          </Button>
        </Group>

        <Text size="xs" c="dimmed" mb="md">
          Reading disk <Code>{disk}</Code>
          {prefix ? (
            <>
              {' '}
              under prefix <Code>{prefix}</Code>
            </>
          ) : null}
        </Text>

        <Stack gap="sm">
          {apps.length === 0 && (
            <Card withBorder radius="md" padding="lg">
              <Text c="dimmed">
                Nothing found. Sparkly looks for a directory containing at least
                one appcast file — <Code>appcast.xml</Code>,{' '}
                <Code>appcast-device.xml</Code>,{' '}
                <Code>appcast-android.xml</Code>,{' '}
                <Code>appcast-android-emulator.xml</Code>, or{' '}
                <Code>appcast-android-aab.xml</Code>.
              </Text>
            </Card>
          )}

          {apps.map((app) => {
            const problems = (app.feeds ?? []).filter(
              (feed) => feed.syncError || feed.itemErrors.length > 0,
            );

            return (
              <Link
                key={app.id}
                href={show(app.slug)}
                className="block no-underline"
              >
                <Card
                  withBorder
                  radius="md"
                  padding="md"
                  className="transition-colors hover:bg-muted/50"
                >
                  <Group wrap="nowrap" gap="md" align="flex-start">
                    <AppIcon name={app.name} iconUrl={app.iconUrl} size={48} />

                    <div className="min-w-0 flex-1">
                      <Group gap="xs" wrap="wrap">
                        <Text fw={600} truncate>
                          {app.name}
                        </Text>

                        {app.isHidden && (
                          <Badge
                            size="xs"
                            variant="light"
                            color="gray"
                            leftSection={<IconEyeOff className="size-3" />}
                          >
                            Hidden
                          </Badge>
                        )}

                        {problems.length > 0 && (
                          <Badge
                            size="xs"
                            variant="light"
                            color="orange"
                            leftSection={
                              <IconAlertTriangle className="size-3" />
                            }
                          >
                            {problems.length} feed
                            {problems.length === 1 ? '' : 's'} need attention
                          </Badge>
                        )}
                      </Group>

                      <Text size="xs" c="dimmed" truncate>
                        <Code>{app.slug}</Code> · {app.buildCount} build
                        {app.buildCount === 1 ? '' : 's'} · synced{' '}
                        {formatRelative(app.lastSyncedAt)}
                      </Text>

                      <Group gap={6} mt={8}>
                        {(app.feeds ?? []).map((feed) => (
                          <Badge key={feed.kind} size="sm" variant="default">
                            {feed.label} · {feed.buildCount}
                          </Badge>
                        ))}
                      </Group>
                    </div>

                    <Group gap={6}>
                      {app.platforms.map((platform) => (
                        <PlatformBadge key={platform} platform={platform} />
                      ))}
                    </Group>
                  </Group>
                </Card>
              </Link>
            );
          })}
        </Stack>
      </div>
    </>
  );
}

AdminApps.layout = {
  breadcrumbs: [{ title: 'Apps', href: index() }],
};
