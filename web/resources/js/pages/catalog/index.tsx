import { IconChevronRight } from '@tabler/icons-react';
import Heading from '@/components/heading';
import { AppIcon } from '@/components/sparkly/app-icon';
import { DeviceManager } from '@/components/sparkly/device-manager';
import { PlatformBadge } from '@/components/sparkly/platform-badge';
import { PushToggle } from '@/components/sparkly/push-toggle';
import { SourceCard } from '@/components/sparkly/source-card';
import { formatRelative } from '@/lib/sparkly';
import { index, show } from '@/routes/catalog';
import { Head, Link } from '@inertiajs/react';
import { Badge, Card, Group, Stack, Text } from '@mantine/core';

export default function CatalogIndex({
  apps,
  devices,
  pushPublicKey,
  indexURL,
}: {
  apps: App.Data.Sparkly.ApplicationData[];
  devices: App.Data.Sparkly.DeviceData[];
  pushPublicKey: string | null;
  indexURL: string | null;
}) {
  return (
    <>
      <Head title="Builds" />

      <div className="mx-auto w-full max-w-5xl p-4">
        <Heading
          title="Builds"
          description="Install a build straight onto this device."
        />

        <div className="grid gap-8 lg:grid-cols-[1fr_18rem]">
          <Stack gap="sm">
            {apps.length === 0 && (
              <Card withBorder radius="md" padding="lg">
                <Text c="dimmed">
                  No apps yet. Once a pipeline publishes an appcast to the build
                  bucket, it shows up here.
                </Text>
              </Card>
            )}

            {apps.map((app) => (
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
                  <Group wrap="nowrap" gap="md">
                    <AppIcon name={app.name} iconUrl={app.iconUrl} size={52} />

                    <div className="min-w-0 flex-1">
                      <Group gap="xs" wrap="wrap">
                        <Text fw={600} truncate>
                          {app.name}
                        </Text>
                        {app.isWatched && (
                          <Badge size="xs" variant="light" color="blue">
                            Watching
                          </Badge>
                        )}
                      </Group>

                      <Text size="xs" c="dimmed" truncate>
                        {app.buildCount} build{app.buildCount === 1 ? '' : 's'}{' '}
                        · updated {formatRelative(app.latestBuildAt)}
                      </Text>

                      <Group gap={6} mt={6}>
                        {app.platforms.map((platform) => (
                          <PlatformBadge key={platform} platform={platform} />
                        ))}
                      </Group>
                    </div>

                    <IconChevronRight className="size-3.5 text-muted-foreground" />
                  </Group>
                </Card>
              </Link>
            ))}
          </Stack>

          <Stack gap="lg">
            <PushToggle
              publicKey={pushPublicKey}
              deviceId={devices[0]?.id ?? null}
            />
            <DeviceManager devices={devices} />
            {indexURL && <SourceCard url={indexURL} />}
          </Stack>
        </div>
      </div>
    </>
  );
}

CatalogIndex.layout = {
  breadcrumbs: [{ title: 'Builds', href: index() }],
};
