import { IconRefresh } from '@tabler/icons-react';
import { AppIcon } from '@/components/sparkly/app-icon';
import { BuildList } from '@/components/sparkly/build-list';
import { PlatformBadge } from '@/components/sparkly/platform-badge';
import { formatRelative } from '@/lib/sparkly';
import { sync } from '@/routes/admin';
import { index, update } from '@/routes/admin/apps';
import { Form, Head, router } from '@inertiajs/react';
import {
  Alert,
  Badge,
  Button,
  Card,
  Code,
  Group,
  List,
  Stack,
  Switch,
  Tabs,
  Text,
  TextInput,
  Textarea,
} from '@mantine/core';

export default function AdminAppShow({
  app,
}: {
  app: App.Data.Sparkly.ApplicationData;
}) {
  const feeds = app.feeds ?? [];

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
            <Text size="xs" c="dimmed">
              <Code>{app.slug}</Code> · synced{' '}
              {formatRelative(app.lastSyncedAt)}
            </Text>
            <Group gap={6} mt={8}>
              {app.platforms.map((platform) => (
                <PlatformBadge key={platform} platform={platform} />
              ))}
            </Group>
          </div>

          <Button
            variant="light"
            onClick={() =>
              router.post(
                sync.url(),
                { app: app.slug },
                { preserveScroll: true },
              )
            }
            leftSection={<IconRefresh className="size-3.5" />}
          >
            Sync
          </Button>
        </Group>

        {app.syncError && (
          <Alert color="red" variant="light" title="Last sync failed" mb="md">
            {app.syncError}
          </Alert>
        )}

        <Card withBorder radius="md" padding="md" mb="lg">
          <Form
            {...update.form(app.slug)}
            options={{ preserveScroll: true }}
            className="space-y-4"
          >
            {({ processing, errors }) => (
              <>
                <Text fw={600}>Details</Text>
                <Text size="xs" c="dimmed">
                  Editing a field here freezes it against the{' '}
                  <Code>app.json</Code> sidecar on the disk.
                </Text>

                <Group grow align="flex-start">
                  <TextInput
                    name="name"
                    label="Name"
                    defaultValue={app.name}
                    required
                    error={errors.name}
                  />
                  <TextInput
                    name="bundle_id"
                    label="Bundle ID"
                    defaultValue={app.bundleId ?? ''}
                    description="Used in the OTA manifest when an item omits it."
                    error={errors.bundle_id}
                  />
                </Group>

                <Textarea
                  name="description"
                  label="Description"
                  defaultValue={app.description ?? ''}
                  autosize
                  minRows={2}
                  error={errors.description}
                />

                {/*
                  An unchecked switch submits nothing, so a false is sent
                  first and the switch overrides it when checked — PHP keeps
                  the last value for a repeated field name.
                */}
                <input type="hidden" name="is_hidden" value="0" />
                <Switch
                  name="is_hidden"
                  value="1"
                  defaultChecked={app.isHidden}
                  label="Hide from testers"
                  description="Also drops it from the published index."
                />

                <Group justify="flex-end">
                  <Button type="submit" loading={processing}>
                    Save
                  </Button>
                </Group>
              </>
            )}
          </Form>
        </Card>

        {feeds.length === 0 ? (
          <Card withBorder radius="md" padding="lg">
            <Text c="dimmed">No feeds found under this prefix.</Text>
          </Card>
        ) : (
          <Tabs defaultValue={feeds[0]?.kind}>
            <Tabs.List mb="md">
              {feeds.map((feed) => (
                <Tabs.Tab key={feed.kind} value={feed.kind}>
                  <Group gap="xs" wrap="nowrap">
                    <span>{feed.label}</span>
                    <Badge size="xs" variant="default">
                      {feed.buildCount}
                    </Badge>
                  </Group>
                </Tabs.Tab>
              ))}
            </Tabs.List>

            {feeds.map((feed) => (
              <Tabs.Panel key={feed.kind} value={feed.kind}>
                <Stack gap="md">
                  <Group gap="sm">
                    <PlatformBadge
                      platform={feed.platform}
                      variant={feed.variant}
                    />
                    <Code>{feed.filename}</Code>
                    <Text size="xs" c="dimmed">
                      synced {formatRelative(feed.lastSyncedAt)}
                    </Text>
                  </Group>

                  {feed.syncError && (
                    <Alert
                      color="red"
                      variant="light"
                      title="Feed failed to parse"
                    >
                      {feed.syncError}
                    </Alert>
                  )}

                  {feed.itemErrors.length > 0 && (
                    <Alert
                      color="orange"
                      variant="light"
                      title={`${feed.itemErrors.length} item${feed.itemErrors.length === 1 ? '' : 's'} rejected`}
                    >
                      <List size="sm" spacing={4}>
                        {feed.itemErrors.map((error) => (
                          <List.Item key={error.version}>
                            <Text size="sm">
                              Version <Code>{error.version}</Code>:{' '}
                              {error.reason}
                            </Text>
                          </List.Item>
                        ))}
                      </List>
                    </Alert>
                  )}

                  <BuildList builds={feed.builds ?? []} mode="admin" />
                </Stack>
              </Tabs.Panel>
            ))}
          </Tabs>
        )}
      </div>
    </>
  );
}

AdminAppShow.layout = {
  breadcrumbs: [{ title: 'Apps', href: index() }],
};
