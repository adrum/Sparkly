import {
  IconDeviceMobile,
  IconPlus,
  IconRosetteDiscountCheck,
  IconTrash,
} from '@tabler/icons-react';
import { detectDevice, formatRelative, platformLabels } from '@/lib/sparkly';
import * as deviceRoutes from '@/routes/devices';
import { Form, router } from '@inertiajs/react';
import {
  ActionIcon,
  Alert,
  Button,
  Card,
  Group,
  Modal,
  Select,
  Stack,
  Text,
  TextInput,
  Tooltip,
} from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { modals } from '@mantine/modals';

/**
 * A tester's registered devices.
 *
 * A browser cannot read an iPhone's UDID, so on iOS the tester registers the
 * device with an enrollment profile instead: iOS reports the UDID itself, and
 * the device is added to the team's provisioning when that is set up. Typing
 * the UDID by hand is still there for everything else.
 */
export function DeviceManager({
  devices,
}: {
  devices: App.Data.Sparkly.DeviceData[];
}) {
  const [opened, { open, close }] = useDisclosure(false);
  const onIOS = detectDevice().platform === 'ios';

  function confirmRemove(device: App.Data.Sparkly.DeviceData) {
    modals.openConfirmModal({
      title: `Remove ${device.name}?`,
      children: (
        <Text size="sm">
          Its notification subscriptions go with it. You can add it again at any
          time.
        </Text>
      ),
      labels: { confirm: 'Remove', cancel: 'Keep' },
      confirmProps: { color: 'red' },
      onConfirm: () => router.delete(deviceRoutes.destroy.url(device.id)),
    });
  }

  return (
    <Stack gap="sm">
      <Group justify="space-between">
        <Text fw={600}>Your devices</Text>
        <Button
          size="xs"
          variant="light"
          onClick={open}
          leftSection={<IconPlus className="size-3" />}
        >
          Add device
        </Button>
      </Group>

      <Alert
        variant="light"
        color="blue"
        icon={<IconDeviceMobile />}
        title={onIOS ? 'Register this device' : 'Registering an iPhone or iPad'}
      >
        {onIOS ? (
          <Stack gap="xs" align="flex-start">
            <Text size="sm">
              iOS reads this device's identifier and sends it here, so test
              builds can be signed for it. Allow the download, then open
              Settings and install the profile. Nothing stays installed.
            </Text>
            {/* A plain link, not an Inertia visit: Safari has to download the profile itself. */}
            <Button component="a" href={deviceRoutes.enroll.url()} size="xs">
              Register this device
            </Button>
          </Stack>
        ) : (
          <Text size="sm">
            Open this page in Safari on the iPhone or iPad and tap Register this
            device. iOS sends its UDID for you.
          </Text>
        )}
      </Alert>

      {devices.length === 0 ? (
        <Text size="sm" c="dimmed">
          No devices yet. Adding one lets an admin match a failed install to a
          missing UDID.
        </Text>
      ) : (
        <Stack gap="xs">
          {devices.map((device) => (
            <Card key={device.id} padding="sm" withBorder radius="md">
              <Group justify="space-between" wrap="nowrap">
                <div className="min-w-0">
                  <Group gap={6} wrap="nowrap">
                    <Text fw={500} truncate>
                      {device.name}
                    </Text>
                    {device.enrolledAt && (
                      <Tooltip
                        label={
                          device.appleRegisteredAt
                            ? 'Registered by iOS and added to the team'
                            : 'Registered by iOS'
                        }
                      >
                        <IconRosetteDiscountCheck
                          className="size-3.5 text-green-600"
                          aria-label="Registered by iOS"
                        />
                      </Tooltip>
                    )}
                  </Group>
                  <Text size="xs" c="dimmed" truncate>
                    {platformLabels[device.platform]}
                    {device.model ? ` · ${device.model}` : ''}
                    {device.osVersion ? ` · ${device.osVersion}` : ''} · seen{' '}
                    {formatRelative(device.lastSeenAt)}
                  </Text>
                </div>

                <ActionIcon
                  variant="subtle"
                  color="red"
                  aria-label={`Remove ${device.name}`}
                  onClick={() => confirmRemove(device)}
                >
                  <IconTrash className="size-3.5" />
                </ActionIcon>
              </Group>
            </Card>
          ))}
        </Stack>
      )}

      <Modal opened={opened} onClose={close} title="Add a device" centered>
        <Form
          {...deviceRoutes.store.form()}
          options={{ preserveScroll: true }}
          onSuccess={close}
          className="space-y-4"
        >
          {({ processing, errors }) => (
            <>
              <TextInput
                name="name"
                label="Name"
                placeholder="Austin's iPhone"
                required
                error={errors.name}
              />

              <Select
                name="platform"
                label="Platform"
                defaultValue="ios"
                data={[
                  { value: 'ios', label: 'iOS' },
                  { value: 'android', label: 'Android' },
                ]}
                error={errors.platform}
              />

              <TextInput
                name="udid"
                label="UDID"
                description="iOS only, optional. Settings → General → About, or Finder."
                error={errors.udid}
              />

              <Group grow>
                <TextInput
                  name="model"
                  label="Model"
                  placeholder="iPhone 15 Pro"
                  error={errors.model}
                />
                <TextInput
                  name="os_version"
                  label="OS version"
                  placeholder="18.2"
                  error={errors.os_version}
                />
              </Group>

              <Group justify="flex-end">
                <Button variant="default" onClick={close} type="button">
                  Cancel
                </Button>
                <Button type="submit" loading={processing}>
                  Add device
                </Button>
              </Group>
            </>
          )}
        </Form>
      </Modal>
    </Stack>
  );
}
