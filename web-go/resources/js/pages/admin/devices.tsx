import {
  IconAlertTriangle,
  IconBell,
  IconRosetteDiscountCheck,
} from '@tabler/icons-react';
import Heading from '@/components/heading';
import { PlatformBadge } from '@/components/sparkly/platform-badge';
import { formatRelative } from '@/lib/sparkly';
import { index, register } from '@/routes/admin/devices';
import { Head, router } from '@inertiajs/react';
import {
  Alert,
  Badge,
  Button,
  Card,
  Code,
  CopyButton,
  Group,
  Pagination,
  Table,
  Text,
  Tooltip,
} from '@mantine/core';

export default function Devices({
  devices,
  canRegisterWithApple,
}: {
  devices: App.Data.PaginatedData<App.Data.Sparkly.DeviceData>;
  canRegisterWithApple: boolean;
}) {
  const udids = devices.data
    .filter((device) => device.platform === 'ios' && device.udid)
    .map((device) => device.udid as string);

  return (
    <>
      <Head title="Devices" />

      <div className="mx-auto w-full max-w-5xl p-4">
        <Heading
          title="Devices"
          description="Devices testers registered from the PWA."
        />

        {!canRegisterWithApple && (
          <Alert color="gray" variant="light" mt="lg">
            <Text size="sm">
              Set APP_STORE_CONNECT_KEY_ID, APP_STORE_CONNECT_ISSUER_ID and
              APP_STORE_CONNECT_PRIVATE_KEY to add enrolled iOS devices to the
              developer account automatically.
            </Text>
          </Alert>
        )}

        {udids.length > 0 && (
          <Alert color="blue" variant="light" mt="lg">
            <Group justify="space-between" wrap="nowrap">
              <Text size="sm">
                {udids.length} iOS UDID{udids.length === 1 ? '' : 's'} to feed
                into your ad-hoc provisioning profile.
              </Text>

              <CopyButton value={udids.join('\n')}>
                {({ copied, copy }) => (
                  <Tooltip label={copied ? 'Copied' : 'Copy all UDIDs'}>
                    <Code
                      className="cursor-pointer px-3 py-1"
                      onClick={copy}
                      role="button"
                    >
                      {copied ? 'Copied' : 'Copy'}
                    </Code>
                  </Tooltip>
                )}
              </CopyButton>
            </Group>
          </Alert>
        )}

        <Card withBorder radius="md" padding={0} mt="md">
          <Table.ScrollContainer minWidth={760}>
            <Table striped highlightOnHover>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>Device</Table.Th>
                  <Table.Th>Owner</Table.Th>
                  <Table.Th>Platform</Table.Th>
                  <Table.Th>UDID</Table.Th>
                  <Table.Th>Apple</Table.Th>
                  <Table.Th>Last seen</Table.Th>
                </Table.Tr>
              </Table.Thead>

              <Table.Tbody>
                {devices.data.length === 0 && (
                  <Table.Tr>
                    <Table.Td colSpan={6}>
                      <Text c="dimmed" ta="center" py="lg">
                        No devices registered yet.
                      </Text>
                    </Table.Td>
                  </Table.Tr>
                )}

                {devices.data.map((device) => (
                  <Table.Tr key={device.id}>
                    <Table.Td>
                      <Group gap="xs" wrap="nowrap">
                        <Text size="sm" fw={500}>
                          {device.name}
                        </Text>
                        {device.hasPushSubscription && (
                          <Tooltip label="Push notifications enabled">
                            <IconBell className="size-3 text-muted-foreground" />
                          </Tooltip>
                        )}
                      </Group>
                      <Text size="xs" c="dimmed">
                        {device.model ?? '—'}
                        {device.osVersion ? ` · ${device.osVersion}` : ''}
                      </Text>
                    </Table.Td>
                    <Table.Td>
                      <Text size="sm">{device.ownerName ?? '—'}</Text>
                      <Text size="xs" c="dimmed">
                        {device.ownerEmail ?? ''}
                      </Text>
                    </Table.Td>
                    <Table.Td>
                      <PlatformBadge platform={device.platform} />
                    </Table.Td>
                    <Table.Td>
                      {device.udid ? (
                        <Group gap={6} wrap="nowrap">
                          <Code className="text-xs">{device.udid}</Code>
                          {device.enrolledAt && (
                            <Tooltip label="Reported by iOS through the enrollment profile">
                              <IconRosetteDiscountCheck
                                className="size-3.5 text-green-600"
                                aria-label="Reported by iOS"
                              />
                            </Tooltip>
                          )}
                        </Group>
                      ) : (
                        <Text size="xs" c="dimmed">
                          not supplied
                        </Text>
                      )}
                    </Table.Td>
                    <Table.Td>
                      <AppleStatus
                        device={device}
                        canRegister={canRegisterWithApple}
                      />
                    </Table.Td>
                    <Table.Td>
                      <Text size="sm">{formatRelative(device.lastSeenAt)}</Text>
                    </Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
        </Card>

        {devices.last_page > 1 && (
          <Group justify="center" mt="md">
            <Pagination
              total={devices.last_page}
              value={devices.current_page}
              onChange={(page) =>
                router.get(index.url(), { page }, { preserveScroll: true })
              }
            />
          </Group>
        )}
      </div>
    </>
  );
}

/** Whether the device is in the developer account, and a way to put it there. */
function AppleStatus({
  device,
  canRegister,
}: {
  device: App.Data.Sparkly.DeviceData;
  canRegister: boolean;
}) {
  if (device.platform !== 'ios' || !device.udid) {
    return (
      <Text size="xs" c="dimmed">
        —
      </Text>
    );
  }

  if (device.appleRegisteredAt) {
    return (
      <Tooltip label={`Registered ${formatRelative(device.appleRegisteredAt)}`}>
        <Badge color="green" variant="light" size="sm">
          Registered
        </Badge>
      </Tooltip>
    );
  }

  return (
    <Group gap={6} wrap="nowrap">
      {device.appleRegistrationError && (
        <Tooltip label={device.appleRegistrationError} multiline w={280}>
          <IconAlertTriangle
            className="size-3.5 text-orange-500"
            aria-label={device.appleRegistrationError}
          />
        </Tooltip>
      )}
      {canRegister ? (
        <Button
          size="compact-xs"
          variant="light"
          onClick={() =>
            router.post(register.url(device.id), {}, { preserveScroll: true })
          }
        >
          {device.appleRegistrationError ? 'Retry' : 'Register'}
        </Button>
      ) : (
        <Text size="xs" c="dimmed">
          not registered
        </Text>
      )}
    </Group>
  );
}

Devices.layout = {
  breadcrumbs: [{ title: 'Devices', href: index() }],
};
