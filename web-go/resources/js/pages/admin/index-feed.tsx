import { IconUpload } from '@tabler/icons-react';
import Heading from '@/components/heading';
import { show, store } from '@/routes/admin/index-feed';
import { Deferred, Head, router } from '@inertiajs/react';
import {
  Alert,
  Button,
  Card,
  Code,
  Group,
  Skeleton,
  Stack,
  Text,
} from '@mantine/core';

type IndexEntry = {
  id: string;
  name: string;
  icon?: string;
  platform: string;
  appcastURL?: string;
  deviceAppcastURL?: string;
};

export default function IndexFeed({
  index,
  indexKey,
  disk,
  autoPublish,
}: {
  index?: { version: number; title: string; apps: IndexEntry[] };
  indexKey: string;
  disk: string;
  autoPublish: boolean;
}) {
  return (
    <>
      <Head title="Index" />

      <div className="mx-auto w-full max-w-4xl p-4">
        <Group justify="space-between" align="flex-start" mb="lg">
          <Heading
            title="Published index"
            description="What the Sparkly macOS app reads."
          />

          <Button
            variant="light"
            onClick={() =>
              router.post(store.url(), {}, { preserveScroll: true })
            }
            leftSection={<IconUpload className="size-3.5" />}
          >
            Publish now
          </Button>
        </Group>

        <Stack gap="md">
          <Card withBorder radius="md" padding="md">
            <Text size="sm">
              Written to <Code>{indexKey}</Code> on disk <Code>{disk}</Code>.
            </Text>
            <Text size="xs" c="dimmed" mt={4}>
              {autoPublish
                ? 'Regenerated automatically after every sync.'
                : 'Automatic publishing is off — this file only updates when you publish here.'}
            </Text>
          </Card>

          <Alert color="blue" variant="light">
            One entry per app per platform. <Code>appcastURL</Code> is the
            desktop-installable feed (simulator or emulator);{' '}
            <Code>deviceAppcastURL</Code> is the hardware feed. A platform
            appears only when at least one of its feeds exists.
          </Alert>

          <Deferred
            data="index"
            fallback={
              <Stack gap="xs">
                <Skeleton height={28} />
                <Skeleton height={180} />
              </Stack>
            }
          >
            {index && (
              <>
                <Text size="sm" c="dimmed">
                  {index.apps.length} entr
                  {index.apps.length === 1 ? 'y' : 'ies'}
                </Text>

                <Card withBorder radius="md" padding={0}>
                  <Code block className="max-h-[32rem] overflow-auto text-xs">
                    {JSON.stringify(index, null, 2)}
                  </Code>
                </Card>
              </>
            )}
          </Deferred>
        </Stack>
      </div>
    </>
  );
}

IndexFeed.layout = {
  breadcrumbs: [{ title: 'Index', href: show() }],
};
