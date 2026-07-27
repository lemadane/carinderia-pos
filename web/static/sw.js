const CACHE_NAME = 'carinderia-pos-cache-v1';

const ASSETS_TO_CACHE = [
  '/',
  '/offline',
  '/static/vendor/bulma/css/bulma.min.css',
  '/static/css/app.css',
  '/static/vendor/htmx/htmx.min.js',
  '/static/vendor/alpine/alpine.min.js',
  '/static/icons/icon-192.png',
  '/static/icons/icon-512.png',
  '/manifest.webmanifest'
];

// Install Event: Cache app shell
self.addEventListener('install', event => {
  event.waitUntil(
    caches.open(CACHE_NAME)
      .then(cache => {
        console.log('[Service Worker] Caching App Shell');
        return cache.addAll(ASSETS_TO_CACHE);
      })
      .then(() => self.skipWaiting())
  );
});

// Activate Event: Clear old caches
self.addEventListener('activate', event => {
  event.waitUntil(
    caches.keys().then(cacheNames => {
      return Promise.all(
        cacheNames.map(cache => {
          if (cache !== CACHE_NAME) {
            console.log('[Service Worker] Clearing old cache:', cache);
            return caches.delete(cache);
          }
        })
      );
    }).then(() => self.clients.claim())
  );
});

// Fetch Event: Network-first for navigation, Cache-first for static assets
self.addEventListener('fetch', event => {
  // Only handle GET requests. Do not cache POST, PUT, DELETE, PATCH mutations.
  if (event.request.method !== 'GET') {
    return;
  }

  const url = new URL(event.request.url);

  // HTML navigation requests
  if (event.request.mode === 'navigate') {
    event.respondWith(
      fetch(event.request)
        .catch(() => {
          // If network fails, serve the cached offline page
          return caches.match('/offline');
        })
    );
    return;
  }

  // Static assets: Cache-first
  event.respondWith(
    caches.match(event.request)
      .then(response => {
        if (response) {
          return response;
        }

        return fetch(event.request).then(fetchResponse => {
          // Cache dynamic static assets that are served locally
          if (fetchResponse.status === 200 && url.pathname.startsWith('/static/')) {
            return caches.open(CACHE_NAME).then(cache => {
              cache.put(event.request, fetchResponse.clone());
              return fetchResponse;
            });
          }
          return fetchResponse;
        });
      })
  );
});
