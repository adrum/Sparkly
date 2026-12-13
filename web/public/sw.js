/**
 * Sparkly service worker.
 *
 * Deliberately minimal: it exists so the site can be installed to a home
 * screen (which is what unlocks the Push API on iOS) and so push messages have
 * somewhere to land. It caches nothing — build listings must never be stale,
 * and artifacts are far too large to hold.
 */

self.addEventListener('install', () => {
  self.skipWaiting();
});

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim());
});

self.addEventListener('push', (event) => {
  let payload = {};

  try {
    payload = event.data ? event.data.json() : {};
  } catch {
    payload = { title: 'New build', body: event.data ? event.data.text() : '' };
  }

  const title = payload.title || 'New build';

  event.waitUntil(
    self.registration.showNotification(title, {
      body: payload.body || '',
      icon: payload.icon || '/icons/icon-192.png',
      badge: payload.badge || '/icons/badge-72.png',
      /** Tagging by app collapses a burst of feeds into one notification. */
      tag: payload.tag || 'sparkly-build',
      renotify: true,
      data: { url: payload.url || '/apps' },
    }),
  );
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();

  const target = event.notification.data?.url || '/apps';

  event.waitUntil(
    self.clients
      .matchAll({ type: 'window', includeUncontrolled: true })
      .then((clients) => {
        /** Focus an existing tab on the same origin rather than opening a new one. */
        for (const client of clients) {
          if (
            client.url.includes(
              new URL(target, self.location.origin).pathname,
            ) &&
            'focus' in client
          ) {
            return client.focus();
          }
        }

        if (clients.length > 0 && 'navigate' in clients[0]) {
          return clients[0].focus().then((client) => client.navigate(target));
        }

        return self.clients.openWindow(target);
      }),
  );
});

/**
 * Chrome can expire a subscription and ask us to renew it. The page re-syncs
 * on next load, so all this needs to do is not throw.
 */
self.addEventListener('pushsubscriptionchange', () => {});
