import {
  ActionIcon,
  Card,
  CopyButton,
  Group,
  Text,
  Tooltip,
} from '@mantine/core';
import { IconCheck, IconCopy } from '@tabler/icons-react';

/**
 * The index URL to add as a source in the Sparkley app, so these builds show
 * up there too.
 */
export function SourceCard({ url }: { url: string }) {
  return (
    <Card withBorder padding="md" radius="md">
      <Text fw={600} size="sm">
        Sparkley source
      </Text>
      <Text size="sm" c="dimmed" mt={4}>
        Add this URL as an index source in the Sparkley app's settings to get
        these builds there.
      </Text>
      <Group gap="xs" mt="sm" wrap="nowrap">
        <Text
          component="code"
          size="xs"
          ff="monospace"
          className="min-w-0 flex-1 truncate rounded-sm bg-muted px-2 py-1.5"
          title={url}
        >
          {url}
        </Text>
        <CopyButton value={url} timeout={1600}>
          {({ copied, copy }) => (
            <Tooltip label={copied ? 'Copied' : 'Copy'} withArrow>
              <ActionIcon
                variant="default"
                size="lg"
                onClick={copy}
                aria-label={copied ? 'Copied' : 'Copy source URL'}
              >
                {copied ? (
                  <IconCheck className="size-4" />
                ) : (
                  <IconCopy className="size-4" />
                )}
              </ActionIcon>
            </Tooltip>
          )}
        </CopyButton>
      </Group>
    </Card>
  );
}
