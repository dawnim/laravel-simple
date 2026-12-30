const cacheName = 'tealisle-offline-v3'
const offline = '/pwa/offline.html'
const icon = '/pwa/icon-192.png'

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(cacheName)
      .then((cache) => cache.addAll([offline, icon].map((url) => new Request(url, { cache: 'reload' }))))
      .then(() => self.skipWaiting())
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((keys) => {
      const stale = keys.filter((key) => key.startsWith('tealisle-offline-') && key !== cacheName)
      return Promise.all([self.clients.claim(), ...stale.map((key) => caches.delete(key))])
    })
  )
})

// 只缓存离线页和图标。正文、消息和账号信息均由服务端实时返回。
self.addEventListener('fetch', (event) => {
  const { request } = event
  const url = new URL(request.url)
  if (request.method !== 'GET' || url.origin !== location.origin) return
  if (url.pathname === icon) {
    event.respondWith(caches.match(request, { cacheName }).then((hit) => hit || fetch(request)))
  } else if (
    request.mode === 'navigate' &&
    /^\/(?:$|download$|(?:u|t|announcements|compose|settings|messages)(?:\/|$))/.test(url.pathname)
  ) {
    event.respondWith(fetch(request).catch(() => caches.match(offline, { cacheName })))
  }
})
