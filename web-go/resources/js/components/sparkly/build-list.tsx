import { IconShieldCheck } from '@tabler/icons-react';
import { InstallButton } from '@/components/sparkly/install-button';
import {
  artifactLabels,
  formatBytes,
  formatRelative,
  notInstallableReason,
} from '@/lib/sparkly';
import {
  Accordion,
  Anchor,
  Badge,
  Code,
  Group,
  Stack,
  Text,
  Tooltip,
} from '@mantine/core';

/**
 * Release notes come from an appcast we do not author, so they are rendered
 * as text rather than HTML. A tester reading a changelog is not worth an
 * injection vector.
 */
function ReleaseNotes({ html }: { html: string }) {
  const text = html
    .replace(/<li[^>]*>/gi, '\n• ')
    .replace(/<\/(p|div|h[1-6]|ul|ol)>/gi, '\n')
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<[^>]+>/g, '')
    .replace(/\n{3,}/g, '\n\n')
    .trim();

  return (
    <Text size="sm" c="dimmed" className="whitespace-pre-line">
      {text || 'No release notes.'}
    </Text>
  );
}

export function BuildList({
  builds,
  mode = 'tester',
  deviceId,
}: {
  builds: App.Data.Sparkly.BuildData[];
  mode?: 'tester' | 'admin';
  deviceId?: number | null;
}) {
  if (builds.length === 0) {
    return (
      <Text size="sm" c="dimmed" py="sm">
        No builds in this feed yet.
      </Text>
    );
  }

  return (
    <Accordion variant="separated" chevronPosition="left">
      {builds.map((build) => (
        <Accordion.Item key={build.id} value={String(build.id)}>
          <Group wrap="nowrap" gap="sm" pr="sm">
            <Accordion.Control>
              <Group gap="sm" wrap="wrap">
                <Text fw={600}>{build.displayVersion}</Text>

                {build.channel && (
                  <Badge size="sm" variant="outline" color="violet">
                    {build.channel}
                  </Badge>
                )}

                <Badge size="sm" variant="default">
                  {artifactLabels[build.artifactType]}
                </Badge>

                {build.isSigned && (
                  <Tooltip label="Signed with an EdDSA key" withArrow>
                    <Badge
                      size="sm"
                      variant="light"
                      color="green"
                      leftSection={<IconShieldCheck className="size-3" />}
                    >
                      Signed
                    </Badge>
                  </Tooltip>
                )}

                <Text size="xs" c="dimmed">
                  {formatRelative(build.publishedAt)} ·{' '}
                  {formatBytes(build.sizeBytes)}
                </Text>
              </Group>
            </Accordion.Control>

            {mode === 'tester' && (
              <InstallButton build={build} deviceId={deviceId} />
            )}
          </Group>

          <Accordion.Panel>
            <Stack gap="sm">
              {/* `<description>` wins over `sparkle:releaseNotesLink`. */}
              {build.releaseNotes ? (
                <ReleaseNotes html={build.releaseNotes} />
              ) : build.releaseNotesUrl ? (
                <Anchor
                  href={build.releaseNotesUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  size="sm"
                >
                  Release notes
                </Anchor>
              ) : (
                <Text size="sm" c="dimmed">
                  No release notes.
                </Text>
              )}

              <Group gap="xl">
                {build.minimumOsVersion && (
                  <Text size="xs" c="dimmed">
                    Requires OS {build.minimumOsVersion}
                  </Text>
                )}

                {build.bundleId && (
                  <Text size="xs" c="dimmed">
                    {build.bundleId}
                  </Text>
                )}
              </Group>

              {mode === 'tester' && notInstallableReason(build) && (
                <Text size="xs" c="dimmed">
                  {notInstallableReason(build)}
                </Text>
              )}

              {mode === 'admin' && (
                <Stack gap={4}>
                  <Text size="xs" c="dimmed">
                    Enclosure
                  </Text>
                  <Code block className="text-xs break-all">
                    {build.enclosureUrl}
                  </Code>
                  {build.enclosureKey ? (
                    <Text size="xs" c="dimmed">
                      Resolves to object{' '}
                      <Code className="text-xs">{build.enclosureKey}</Code> —
                      downloads are pre-signed.
                    </Text>
                  ) : (
                    <Text size="xs" c="orange">
                      Not resolvable to an object on the build disk. Clients get
                      this URL as-is, so it has to be publicly reachable.
                    </Text>
                  )}
                </Stack>
              )}
            </Stack>
          </Accordion.Panel>
        </Accordion.Item>
      ))}
    </Accordion>
  );
}
