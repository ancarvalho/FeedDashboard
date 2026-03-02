const CACHE_NAME = "dashboard-cache-v1";
const STATIC_ASSETS = [
  "/",
  "/static/css/theme.css",
  "/static/css/styles.css",
  "/static/js/lib/htmx.js",
  "/static/js/lib/sortable.min.js",
  "/static/js/editMode.js",
  "/static/js/layout_changes.js",
  "/static/js/mobile_ui.js",
  "/static/js/page_manager.js",
  "/static/js/tabs.js",
  "/static/js/modal.js",
  "/static/js/dropdown.js",
  "/static/js/theme.js",
  "/static/js/toast.js",
  "/static/js/ws.js",
  "/static/icons/logo.svg",
  "/manifest.json",
];

self.addEventListener("install", (event) => {
  console.log("[Service Worker] Install");
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => {
      console.log("[Service Worker] Pre-caching offline page");
      return cache.addAll(STATIC_ASSETS);
    }),
  );
  self.skipWaiting();
});

self.addEventListener("activate", (event) => {
  console.log("[Service Worker] Activate");
  event.waitUntil(
    caches.keys().then((cacheNames) => {
      return Promise.all(
        cacheNames.map((cacheName) => {
          if (cacheName !== CACHE_NAME) {
            console.log(
              "[Service Worker] Removing old cache",
              cacheName,
            );
            return caches.delete(cacheName);
          }
        }),
      );
    }),
  );
  return self.clients.claim();
});

self.addEventListener("fetch", (event) => {
  const { request } = event;
  const url = new URL(request.url);

  // Bypass caching for video/stream providers
  if (
    url.hostname.includes("youtube.com") ||
    url.hostname.includes("twitch.tv") ||
    url.hostname.includes("kick.com") ||
    url.hostname.includes("googlevideo.com") ||
    url.pathname.includes("/events")
  ) {
    return;
  }

  if (request.mode === "navigate") {
    event.respondWith(
      fetch(request)
        .then((response) => {
          if (response.ok) {
            const responseClone = response.clone();
            caches.open(CACHE_NAME).then((cache) => {
              cache.put(request, responseClone);
            });
          }
          return response;
        })
        .catch(() => {
          return caches.match("/");
        }),
    );
    return;
  }

  event.respondWith(
    caches.match(request).then((response) => {
      if (response) {
        return response;
      }
      return fetch(request).then((networkResponse) => {
        return networkResponse;
      });
    }),
  );
});

self.addEventListener("push", (event) => {
  console.log("[Service Worker] Push Received.");
  let data = { title: "New Notification", body: "You have a new update." };

  if (event.data) {
    try {
      data = event.data.json();
    } catch (e) {
      data = { title: "New Notification", body: event.data.text() };
    }
  }

  const options = {
    body: data.body,
    icon: "/static/icons/logo.svg",
    badge: "/static/icons/logo.svg",
    data: data.url || "/",
  };

  event.waitUntil(self.registration.showNotification(data.title, options));
});

self.addEventListener("notificationclick", (event) => {
  console.log("[Service Worker] Notification click Received.");
  event.notification.close();

  event.waitUntil(
    clients.matchAll({ type: "window" }).then((clientList) => {
      for (const client of clientList) {
        if (client.url === event.notification.data && "focus" in client) {
          return client.focus();
        }
      }
      if (clients.openWindow) {
        return clients.openWindow(event.notification.data);
      }
    }),
  );
});
