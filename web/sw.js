'use strict';

// Cache-first service worker. Everything the PWA needs is precached on install,
// so after the first visit the app never touches the network again — that is
// the whole point of an offline generator.
//
// Bump CACHE_VERSION on every release; the old cache is dropped on activate.
const CACHE_VERSION = 'pwdg-v1';
const PRECACHE = [
  './',
  'index.html',
  'app.js',
  'styles.css',
  'manifest.webmanifest',
  'vendor/wasm_exec.js',
  'pwdg.wasm',
  'icon-192.png',
  'icon-512.png',
];

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(CACHE_VERSION)
      .then((cache) => cache.addAll(PRECACHE))
      .then(() => self.skipWaiting()),
  );
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((key) => key !== CACHE_VERSION).map((key) => caches.delete(key))))
      .then(() => self.clients.claim()),
  );
});

self.addEventListener('fetch', (event) => {
  const request = event.request;
  if (request.method !== 'GET') return;

  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return; // never proxy third parties

  event.respondWith(
    caches.match(request).then((cached) => {
      if (cached) return cached;
      return fetch(request)
        .then((response) => {
          // Cache successful same-origin GETs so a later version of the app is
          // still available offline.
          if (response.ok) {
            const copy = response.clone();
            caches.open(CACHE_VERSION).then((cache) => cache.put(request, copy));
          }
          return response;
        })
        .catch(() => {
          if (request.mode === 'navigate') return caches.match('index.html');
          return Response.error();
        });
    }),
  );
});
