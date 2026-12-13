import { sendJson } from '@/lib/http';
import { destroy, store } from '@/routes/push';

/**
 * The PushManager wants the VAPID public key as raw bytes, not the base64url
 * string the server hands out.
 */
function decodeVapidKey(base64: string): Uint8Array {
  const padded = (base64 + '='.repeat((4 - (base64.length % 4)) % 4))
    .replace(/-/g, '+')
    .replace(/_/g, '/');

  const binary = atob(padded);
  const bytes = new Uint8Array(binary.length);

  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i);
  }

  return bytes;
}

function encodeKey(buffer: ArrayBuffer | null): string {
  if (!buffer) {
    return '';
  }

  return btoa(String.fromCharCode(...new Uint8Array(buffer)))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '');
}

export function pushSupported(): boolean {
  return (
    typeof window !== 'undefined' &&
    'serviceWorker' in navigator &&
    'PushManager' in window &&
    'Notification' in window
  );
}

/**
 * iOS only exposes the Push API to a site that has been added to the home
 * screen, and reports nothing useful otherwise — worth saying out loud rather
 * than leaving the toggle mysteriously broken.
 */
export function requiresHomeScreenInstall(): boolean {
  const isIos = /iPad|iPhone|iPod/.test(navigator.userAgent);
  const standalone =
    window.matchMedia('(display-mode: standalone)').matches ||
    (window.navigator as { standalone?: boolean }).standalone === true;

  return isIos && !standalone;
}

export async function registerServiceWorker(): Promise<ServiceWorkerRegistration | null> {
  if (!('serviceWorker' in navigator)) {
    return null;
  }

  try {
    return await navigator.serviceWorker.register('/sw.js', { scope: '/' });
  } catch {
    return null;
  }
}

export async function currentSubscription(): Promise<PushSubscription | null> {
  if (!pushSupported()) {
    return null;
  }

  const registration = await navigator.serviceWorker.ready;

  return registration.pushManager.getSubscription();
}

export async function subscribeToPush(
  publicKey: string,
  deviceId?: number | null,
): Promise<PushSubscription> {
  const permission = await Notification.requestPermission();

  if (permission !== 'granted') {
    throw new Error('Notification permission was not granted.');
  }

  const registration = await navigator.serviceWorker.ready;

  const subscription =
    (await registration.pushManager.getSubscription()) ??
    (await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: decodeVapidKey(publicKey) as BufferSource,
    }));

  await sendJson('POST', store.url(), {
    endpoint: subscription.endpoint,
    keys: {
      p256dh: encodeKey(subscription.getKey('p256dh')),
      auth: encodeKey(subscription.getKey('auth')),
    },
    device_id: deviceId ?? null,
  });

  return subscription;
}

export async function unsubscribeFromPush(): Promise<void> {
  const subscription = await currentSubscription();

  if (!subscription) {
    return;
  }

  await sendJson('DELETE', destroy.url(), {
    endpoint: subscription.endpoint,
  });

  await subscription.unsubscribe();
}
