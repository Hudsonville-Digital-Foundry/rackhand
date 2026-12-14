// Rackhand's service worker. It shows the notifications Rackhand pushes, opens the page one is
// about when it's tapped, and shows a short offline page when Rackhand can't be reached, such as
// when the cluster it runs in is down. Pages themselves are never cached: they always come from
// the server, so what they show is live.

const OFFLINE = '/offline.html';
const CACHE = 'rackhand-offline-v1';

self.addEventListener('install', (event) => {
    event.waitUntil(
        caches
            .open(CACHE)
            .then((cache) => cache.addAll([OFFLINE, '/icon-192.png']))
            .then(() => self.skipWaiting()),
    );
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches
            .keys()
            .then((keys) => Promise.all(keys.filter((key) => key !== CACHE).map((key) => caches.delete(key))))
            .then(() => self.clients.claim()),
    );
});

self.addEventListener('fetch', (event) => {
    if (event.request.mode !== 'navigate') {
        return;
    }
    event.respondWith(fetch(event.request).catch(() => caches.match(OFFLINE)));
});

self.addEventListener('push', (event) => {
    let message = {};
    try {
        message = event.data ? event.data.json() : {};
    } catch {
        message = { body: event.data ? event.data.text() : '' };
    }

    const url =
        typeof message.url === 'string' && message.url.startsWith('/') && !message.url.startsWith('//')
            ? message.url
            : '/';

    // Safari ends a subscription whose push shows nothing, so every push shows a notification.
    event.waitUntil(
        self.registration.showNotification(message.title || 'Rackhand', {
            body: message.body || '',
            icon: '/icon-192.png',
            badge: '/icon-192.png',
            tag: message.tag || undefined,
            renotify: Boolean(message.tag),
            data: { url },
        }),
    );
});

self.addEventListener('notificationclick', (event) => {
    event.notification.close();
    const target = new URL(event.notification.data?.url || '/', self.location.origin).href;

    event.waitUntil(
        (async () => {
            const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
            for (const client of windows) {
                if (new URL(client.url).origin === self.location.origin && 'focus' in client) {
                    await client.focus();
                    if ('navigate' in client) {
                        return client.navigate(target).catch(() => self.clients.openWindow(target));
                    }
                    return undefined;
                }
            }
            return self.clients.openWindow(target);
        })(),
    );
});
