// Service worker minimal: cache shell UI supaya bisa Add to Home Screen.
// PENTING: PWA ini TIDAK menggantikan server Go — server tetap harus jalan
// di localhost:8080, karena parse/convert/decode/simpan dikerjakan server.
self.addEventListener('install', (e) => {
  e.waitUntil(caches.open('qris-d-v1').then((c) => c.addAll(['/', '/style.css', '/app.js', '/manifest.json'])));
  self.skipWaiting();
});
self.addEventListener('fetch', (e) => {
  if (e.request.url.includes('/api/')) return; // API selalu ke server, jangan cache.
  e.respondWith(caches.match(e.request).then((r) => r || fetch(e.request)));
});
