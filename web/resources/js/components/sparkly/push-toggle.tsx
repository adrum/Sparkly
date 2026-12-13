import {
  currentSubscription,
  pushSupported,
  registerServiceWorker,
  requiresHomeScreenInstall,
  subscribeToPush,
  unsubscribeFromPush,
} from '@/lib/push';
import { Alert, Switch } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useEffect, useState } from 'react';

/**
 * Enables browser push for new builds. Everything here degrades quietly: a
 * browser without push support just never sees the switch.
 */
export function PushToggle({
  publicKey,
  deviceId,
}: {
  publicKey: string | null;
  deviceId?: number | null;
}) {
  const [enabled, setEnabled] = useState(false);
  const [busy, setBusy] = useState(false);
  const [supported, setSupported] = useState(false);
  const [needsHomeScreen, setNeedsHomeScreen] = useState(false);

  useEffect(() => {
    if (!publicKey || !pushSupported()) {
      setNeedsHomeScreen(requiresHomeScreenInstall());

      return;
    }

    setSupported(true);

    void registerServiceWorker()
      .then(() => currentSubscription())
      .then((subscription) => setEnabled(subscription !== null));
  }, [publicKey]);

  async function toggle(next: boolean) {
    setBusy(true);

    try {
      if (next) {
        await subscribeToPush(publicKey as string, deviceId);
        setEnabled(true);
        notifications.show({
          title: 'Notifications on',
          message: 'You will be pinged when a new build lands.',
        });
      } else {
        await unsubscribeFromPush();
        setEnabled(false);
      }
    } catch (error) {
      notifications.show({
        color: 'red',
        title: 'Could not change notifications',
        message:
          error instanceof Error ? error.message : 'Something went wrong.',
      });
    } finally {
      setBusy(false);
    }
  }

  if (needsHomeScreen) {
    return (
      <Alert color="blue" variant="light" title="Add to Home Screen">
        iOS only allows notifications once this site is installed to your home
        screen. Tap Share, then Add to Home Screen, and open it from there.
      </Alert>
    );
  }

  if (!supported) {
    return null;
  }

  return (
    <Switch
      checked={enabled}
      disabled={busy}
      onChange={(event) => void toggle(event.currentTarget.checked)}
      label="Notify me about new builds"
      description="Browser notifications, on this device"
    />
  );
}
