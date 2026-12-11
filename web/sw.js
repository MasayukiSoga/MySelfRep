'use strict';
// Service Worker: アプリのインストール、オフライン起動、プッシュ通知の受信を担当する。

const CACHE = 'chat-shell-v1';
const SHELL = ['/', '/index.html', '/app.js', '/style.css', '/manifest.webmanifest', '/icon.svg', '/icon-192.png', '/badge-96.png'];

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(SHELL)).then(() => self.skipWaiting()));
});

self.addEventListener('activate', (e) => {
  e.waitUntil((async () => {
    for (const k of await caches.keys()) if (k !== CACHE) await caches.delete(k);
    await self.clients.claim();
  })());
});

// 画面ファイルはネット優先(常に最新)、圏外のときだけキャッシュを使う。API・WS・添付は触らない。
self.addEventListener('fetch', (e) => {
  const url = new URL(e.request.url);
  if (e.request.method !== 'GET' || url.origin !== location.origin) return;
  if (url.pathname.startsWith('/api/') || url.pathname.startsWith('/files/') || url.pathname === '/ws') return;
  e.respondWith((async () => {
    try {
      const res = await fetch(e.request);
      if (res.ok) {
        const copy = res.clone();
        caches.open(CACHE).then((c) => c.put(e.request, copy));
      }
      return res;
    } catch (err) {
      const hit = await caches.match(e.request, { ignoreSearch: true });
      if (hit) return hit;
      if (e.request.mode === 'navigate') return caches.match('/');
      throw err;
    }
  })());
});

// ---- プッシュ通知 ----

self.addEventListener('push', (e) => {
  let d = {};
  try { d = e.data ? e.data.json() : {}; } catch (_) { /* ignore */ }
  e.waitUntil((async () => {
    const tag = 'room-' + (d.room_id || 0);
    // 同じルームの未読通知はまとめる(最新5件を表示)
    const prev = await self.registration.getNotifications({ tag });
    const old = prev.length && prev[0].data ? prev[0].data : { lines: [], count: 0 };
    const lines = old.lines.concat(`${d.sender || ''}: ${d.text || ''}`).slice(-5);
    const count = old.count + 1;
    const room = d.room ? '#' + d.room : 'チャット';
    const title = count > 1 ? `${room} (${count}件の新着)` : `${d.sender || ''}  ${room}`;
    const body = count > 1 ? lines.join('\n') : (d.text || '');
    await self.registration.showNotification(title, {
      body,
      tag,
      renotify: true,
      icon: '/icon-192.png',
      badge: '/badge-96.png',
      data: { room_id: d.room_id, lines, count },
    });
  })());
});

self.addEventListener('notificationclick', (e) => {
  e.notification.close();
  const roomId = e.notification.data && e.notification.data.room_id;
  e.waitUntil((async () => {
    const wins = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    for (const w of wins) {
      w.postMessage({ type: 'open-room', room_id: roomId });
      return w.focus();
    }
    return self.clients.openWindow(roomId ? `/#room=${roomId}` : '/');
  })());
});

// ブラウザ側で購読が更新されたらサーバーに登録し直す
self.addEventListener('pushsubscriptionchange', (e) => {
  e.waitUntil((async () => {
    const res = await fetch('/api/push/key', { credentials: 'same-origin' });
    if (!res.ok) return;
    const { key } = await res.json();
    const pad = '='.repeat((4 - (key.length % 4)) % 4);
    const raw = atob((key + pad).replace(/-/g, '+').replace(/_/g, '/'));
    const sub = await self.registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: Uint8Array.from(raw, (c) => c.charCodeAt(0)),
    });
    await fetch('/api/push/subscribe', {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(sub.toJSON()),
    });
  })());
});
