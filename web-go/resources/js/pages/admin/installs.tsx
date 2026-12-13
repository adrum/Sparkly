import type { AppColor } from '@/colors';
import Heading from '@/components/heading';
import { formatRelative } from '@/lib/sparkly';
import { index } from '@/routes/admin/installs';
import { Head, router } from '@inertiajs/react';
import { Badge, Card, Group, Pagination, Table, Text } from '@mantine/core';

const statusColors: Record<App.Enums.InstallStatus, AppColor> = {
  requested: 'blue',
  downloaded: 'green',
  rejected: 'orange',
  failed: 'red',
};

export default function Installs({
  events,
}: {
  events: App.Data.PaginatedData<App.Data.Sparkly.InstallEventData>;
}) {
  return (
    <>
      <Head title="Installs" />

      <div className="mx-auto w-full max-w-5xl p-4">
        <Heading
          title="Installs"
          description="Every install a tester started from the PWA."
        />

        <Card withBorder radius="md" padding={0} mt="lg">
          <Table.ScrollContainer minWidth={720}>
            <Table striped highlightOnHover>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>When</Table.Th>
                  <Table.Th>App</Table.Th>
                  <Table.Th>Build</Table.Th>
                  <Table.Th>Tester</Table.Th>
                  <Table.Th>Device</Table.Th>
                  <Table.Th>Status</Table.Th>
                </Table.Tr>
              </Table.Thead>

              <Table.Tbody>
                {events.data.length === 0 && (
                  <Table.Tr>
                    <Table.Td colSpan={6}>
                      <Text c="dimmed" ta="center" py="lg">
                        No installs recorded yet.
                      </Text>
                    </Table.Td>
                  </Table.Tr>
                )}

                {events.data.map((event) => (
                  <Table.Tr key={event.id}>
                    <Table.Td>
                      <Text size="sm">{formatRelative(event.createdAt)}</Text>
                    </Table.Td>
                    <Table.Td>{event.appName ?? event.appSlug ?? '—'}</Table.Td>
                    <Table.Td>{event.buildVersion ?? '—'}</Table.Td>
                    <Table.Td>{event.userName ?? '—'}</Table.Td>
                    <Table.Td>{event.deviceName ?? '—'}</Table.Td>
                    <Table.Td>
                      <Group gap="xs" wrap="nowrap">
                        <Badge
                          size="sm"
                          variant="light"
                          color={statusColors[event.status]}
                        >
                          {event.status}
                        </Badge>
                        {event.error && (
                          <Text size="xs" c="dimmed" lineClamp={1}>
                            {event.error}
                          </Text>
                        )}
                      </Group>
                    </Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
        </Card>

        {events.last_page > 1 && (
          <Group justify="center" mt="md">
            <Pagination
              total={events.last_page}
              value={events.current_page}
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

Installs.layout = {
  breadcrumbs: [{ title: 'Installs', href: index() }],
};
