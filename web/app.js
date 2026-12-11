'use strict';

const $ = (s) => document.querySelector(s);
const el = (tag, cls, text) => {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
};

const isTouch = matchMedia('(pointer: coarse)').matches;
const isStandalone = matchMedia('(display-mode: standalone)').matches;

const state = {
  me: null,
  users: new Map(),     // id -> user
  online: new Set(),
  rooms: new Map(),     // id -> room
  roomId: null,
  messages: [],         // 表示中ルームのメッセージ(古い順)
  hasMore: true,
  loadingOlder: false,
  unread: new Map(),    // roomId -> 件数
  ws: null,
  wsRetry: 0,
  file: null,
};

// ---------- API ----------

async function api(method, path, body) {
  const opt = { method, headers: {}, credentials: 'same-origin' };
  if (body instanceof FormData) {
    opt.body = body;
  } else if (body !== undefined) {
    opt.headers['Content-Type'] = 'application/json';
    opt.body = JSON.stringify(body);
  }
  const res = await fetch(path, opt);
  let data = null;
  try { data = await res.json(); } catch (_) { /* 空レスポンス */ }
  if (!res.ok) {
    const err = new Error((data && data.error) || `エラー (${res.status})`);
    err.status = res.status;
    throw err;
  }
  return data;
}

// ---------- 既読管理(端末ごとに localStorage) ----------

const seenKey = (id) => `seen:${id}`;
const getSeen = (id) => Number(localStorage.getItem(seenKey(id)) || 0);
function markSeen(roomId, msgId) {
  if (msgId > getSeen(roomId)) localStorage.setItem(seenKey(roomId), String(msgId));
  state.unread.delete(roomId);
  renderRooms();
  clearNotifications(roomId);
}

// 読んだルームの通知を通知欄から消す
async function clearNotifications(roomId) {
  if (!('serviceWorker' in navigator) || document.hidden) return;
  try {
    const reg = await navigator.serviceWorker.getRegistration();
    if (!reg) return;
    for (const n of await reg.getNotifications({ tag: 'room-' + roomId })) n.close();
  } catch (_) { /* ignore */ }
}

// ---------- 認証画面 ----------

function showAuth(mode) {
  $('#app').classList.add('hidden');
  $('#auth').classList.remove('hidden');
  $('#login-form').classList.toggle('hidden', mode !== 'login');
  $('#register-form').classList.toggle('hidden', mode !== 'register');
  $('#auth-error').textContent = '';
}

$('#to-register').addEventListener('click', (e) => { e.preventDefault(); showAuth('register'); });
$('#to-login').addEventListener('click', (e) => { e.preventDefault(); showAuth('login'); });

$('#login-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const f = new FormData(e.target);
  try {
    state.me = await api('POST', '/api/login', { name: f.get('name'), password: f.get('password') });
    e.target.reset();
    startApp();
  } catch (err) {
    $('#auth-error').textContent = err.message;
  }
});

$('#register-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const f = new FormData(e.target);
  try {
    state.me = await api('POST', '/api/register', Object.fromEntries(f.entries()));
    e.target.reset();
    history.replaceState(null, '', location.pathname);
    startApp();
  } catch (err) {
    $('#auth-error').textContent = err.message;
  }
});

// ---------- 起動 ----------

async function init() {
  const m = location.hash.match(/invite=([0-9a-f]+)/);
  // 通知をタップして起動された場合は該当ルームを開く
  const r = location.hash.match(/room=(\d+)/);
  if (r) {
    localStorage.setItem('lastRoom', r[1]);
    history.replaceState(null, '', location.pathname);
  }
  try {
    state.me = await api('GET', '/api/me');
    startApp();
  } catch (err) {
    if (err.status === undefined) {
      // 圏外などでサーバーに届かない
      showAuth('login');
      $('#auth-error').textContent = 'サーバーに接続できません。電波の良い場所で自動的に再接続します。';
      window.addEventListener('online', init, { once: true });
      setTimeout(() => { if (!state.me) init(); }, 15000);
      return;
    }
    if (m) {
      showAuth('register');
      $('#register-form [name=invite]').value = m[1];
    } else {
      showAuth('login');
    }
  }
}

async function startApp() {
  $('#auth').classList.add('hidden');
  $('#app').classList.remove('hidden');
  $('#me-name').textContent = state.me.display_name;
  $('#admin-section').classList.toggle('hidden', !state.me.is_admin);
  setupPush(false).finally(updateBanner);
  await refreshAll();
  connectWS();
}

async function refreshAll() {
  const [u, rooms] = await Promise.all([api('GET', '/api/users'), api('GET', '/api/rooms')]);
  state.users = new Map(u.users.map((x) => [x.id, x]));
  state.online = new Set(u.online);
  state.rooms = new Map(rooms.map((r) => [r.id, r]));
  // 未読判定: 最後に見たID以降に新着があるルーム
  state.unread.clear();
  for (const r of rooms) {
    if (r.last_message_id > getSeen(r.id)) state.unread.set(r.id, -1); // -1 = 件数不明の未読
  }
  renderUsers();
  let target = state.roomId || Number(localStorage.getItem('lastRoom'));
  if (!state.rooms.has(target)) target = rooms.length ? rooms[0].id : null;
  if (target) await selectRoom(target, true);
}

// ---------- WebSocket ----------

function connectWS() {
  if (state.ws) return;
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
  const ws = new WebSocket(`${proto}//${location.host}/ws`);
  state.ws = ws;
  let opened = false;
  ws.onopen = () => {
    opened = true;
    // 再接続時は取りこぼしを避けるため最新状態を取り直す
    if (state.wsRetry > 0) refreshAll().catch(() => {});
    state.wsRetry = 0;
    $('#conn-status').textContent = '';
    sendVisibility();
  };
  ws.onmessage = (e) => {
    let ev;
    try { ev = JSON.parse(e.data); } catch (_) { return; }
    handleEvent(ev);
  };
  ws.onclose = async () => {
    state.ws = null;
    if (!state.me) return;
    $('#conn-status').textContent = '再接続中…';
    if (!opened) {
      // セッション切れの可能性を確認
      try { await api('GET', '/api/me'); } catch (err) {
        if (err.status === 401) { logoutLocal(); return; }
      }
    }
    state.wsRetry++;
    const delay = Math.min(30000, 1000 * 2 ** Math.min(state.wsRetry, 5));
    setTimeout(connectWS, delay);
  };
}

// 表示状態をサーバーに伝える(前面にいる間はプッシュ通知を送らないため)
function sendVisibility() {
  if (state.ws && state.ws.readyState === WebSocket.OPEN) {
    state.ws.send(JSON.stringify({ type: 'visibility', visible: !document.hidden }));
  }
}

// アプリを背面から戻したとき: 切れていれば再接続、しばらく離れていたら最新を取り直す
let hiddenAt = 0;
document.addEventListener('visibilitychange', () => {
  sendVisibility();
  if (document.hidden) {
    hiddenAt = Date.now();
    return;
  }
  if (!state.me) return;
  if (!state.ws) {
    connectWS();
  } else if (hiddenAt && Date.now() - hiddenAt > 30000) {
    // 接続が生きているように見えても、端末のスリープ中に取りこぼしている可能性がある
    refreshAll().catch(() => {});
  }
  if (state.roomId) {
    maybeMarkSeen();
    clearNotifications(state.roomId);
  }
  updateTitle();
});
window.addEventListener('pagehide', () => {
  if (state.ws && state.ws.readyState === WebSocket.OPEN) state.ws.send(JSON.stringify({ type: 'visibility', visible: false }));
});

function handleEvent(ev) {
  switch (ev.type) {
    case 'message': onMessage(ev.message); break;
    case 'deleted':
      if (ev.room_id === state.roomId) {
        state.messages = state.messages.filter((m) => m.id !== ev.id);
        renderMessages('keep');
      }
      break;
    case 'room':
      state.rooms.set(ev.room.id, ev.room);
      renderRooms();
      break;
    case 'user':
      state.users.set(ev.user.id, ev.user);
      if (state.me && ev.user.id === state.me.id) {
        state.me.display_name = ev.user.display_name;
        $('#me-name').textContent = ev.user.display_name;
      }
      renderUsers();
      renderMessages('keep');
      break;
    case 'presence':
      state.online = new Set(ev.online || []);
      renderUsers();
      break;
  }
}

function onMessage(m) {
  const room = state.rooms.get(m.room_id);
  if (room) room.last_message_id = m.id;
  const mine = state.me && m.user_id === state.me.id;
  if (m.room_id === state.roomId) {
    if (!state.messages.some((x) => x.id === m.id)) {
      state.messages.push(m);
      renderMessages(mine ? 'bottom' : 'auto');
    }
    if (mine) markSeen(m.room_id, m.id); else maybeMarkSeen();
  } else if (!mine) {
    const n = state.unread.get(m.room_id);
    state.unread.set(m.room_id, n > 0 ? n + 1 : 1);
    renderRooms();
  }
  updateTitle();
}

function maybeMarkSeen() {
  if (document.hidden || !state.messages.length) return;
  const box = $('#messages');
  if (box.scrollHeight - box.scrollTop - box.clientHeight < 80) {
    markSeen(state.roomId, state.messages[state.messages.length - 1].id);
    updateTitle();
  }
}

// ---------- ルーム ----------

function renderRooms() {
  const ul = $('#room-list');
  ul.replaceChildren();
  for (const r of state.rooms.values()) {
    const li = el('li');
    li.append(el('span', null, '# ' + r.name));
    const n = state.unread.get(r.id);
    if (n && r.id !== state.roomId) {
      li.classList.add('unread');
      if (n > 0) li.append(el('span', 'badge', String(n)));
    }
    if (r.id === state.roomId) li.classList.add('active');
    li.addEventListener('click', () => { selectRoom(r.id); closeSidebar(); });
    ul.append(li);
  }
  updateTitle();
}

async function selectRoom(id, force) {
  if (id === state.roomId && !force) return;
  state.roomId = id;
  localStorage.setItem('lastRoom', String(id));
  const room = state.rooms.get(id);
  $('#room-title').textContent = room ? '# ' + room.name : '';
  state.messages = [];
  state.hasMore = true;
  renderRooms();
  renderMessages('bottom');
  try {
    const msgs = await api('GET', `/api/rooms/${id}/messages?limit=50`);
    if (state.roomId !== id) return; // 読み込み中に切り替えられた
    state.messages = msgs;
    state.hasMore = msgs.length === 50;
    renderMessages('bottom');
    if (msgs.length) markSeen(id, msgs[msgs.length - 1].id);
    else { state.unread.delete(id); renderRooms(); }
  } catch (err) {
    if (err.status === 401) logoutLocal();
  }
  $('#input').focus({ preventScroll: true });
}

async function loadOlder() {
  if (state.loadingOlder || !state.hasMore || !state.messages.length) return;
  state.loadingOlder = true;
  const id = state.roomId;
  try {
    const msgs = await api('GET', `/api/rooms/${id}/messages?limit=50&before=${state.messages[0].id}`);
    if (state.roomId !== id) return;
    state.hasMore = msgs.length === 50;
    state.messages = msgs.concat(state.messages);
    renderMessages('keep');
  } finally {
    state.loadingOlder = false;
  }
}

$('#messages').addEventListener('scroll', () => {
  const box = $('#messages');
  if (box.scrollTop < 60) loadOlder();
  maybeMarkSeen();
});

$('#new-room-btn').addEventListener('click', async () => {
  const name = prompt('新しいルーム名');
  if (!name || !name.trim()) return;
  try {
    const room = await api('POST', '/api/rooms', { name: name.trim() });
    state.rooms.set(room.id, room);
    selectRoom(room.id);
    closeSidebar();
  } catch (err) {
    alert(err.message);
  }
});

// ---------- メンバー ----------

function renderUsers() {
  const ul = $('#user-list');
  ul.replaceChildren();
  const users = [...state.users.values()].sort((a, b) =>
    (state.online.has(b.id) - state.online.has(a.id)) || a.display_name.localeCompare(b.display_name, 'ja'));
  for (const u of users) {
    const li = el('li');
    if (state.online.has(u.id)) li.classList.add('online');
    li.append(el('span', 'dot'), el('span', null, u.display_name));
    li.title = '@' + u.name;
    ul.append(li);
  }
}

// ---------- メッセージ表示 ----------

const pad = (n) => String(n).padStart(2, '0');
const fmtTime = (d) => `${pad(d.getHours())}:${pad(d.getMinutes())}`;
const WEEK = ['日', '月', '火', '水', '木', '金', '土'];
const fmtDate = (d) => `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日(${WEEK[d.getDay()]})`;

// URLを安全にリンク化(innerHTMLは使わない)
function appendLinkified(parent, text) {
  const re = /https?:\/\/[^\s<>"'）」]+/g;
  let last = 0;
  for (const m of text.matchAll(re)) {
    if (m.index > last) parent.append(text.slice(last, m.index));
    const a = el('a', null, m[0]);
    a.href = m[0];
    a.target = '_blank';
    a.rel = 'noopener noreferrer';
    parent.append(a);
    last = m.index + m[0].length;
  }
  if (last < text.length) parent.append(text.slice(last));
}

function fmtSize(n) {
  if (n < 1024) return n + ' B';
  if (n < 1024 * 1024) return (n / 1024).toFixed(1) + ' KB';
  return (n / 1024 / 1024).toFixed(1) + ' MB';
}

function renderMessages(scroll) {
  const box = $('#messages');
  const atBottom = box.scrollHeight - box.scrollTop - box.clientHeight < 80;
  const fromBottom = box.scrollHeight - box.scrollTop;

  const frag = document.createDocumentFragment();
  if (state.messages.length && state.hasMore) frag.append(el('div', 'load-more', '上にスクロールで過去のメッセージ'));
  if (!state.messages.length) frag.append(el('div', 'empty', 'まだメッセージはありません'));

  let prev = null;
  for (const m of state.messages) {
    const d = new Date(m.created_at);
    const day = d.toDateString();
    if (!prev || new Date(prev.created_at).toDateString() !== day) {
      frag.append(el('div', 'date-sep', fmtDate(d)));
      prev = null;
    }
    const head = !prev || prev.user_id !== m.user_id || m.created_at - prev.created_at > 5 * 60 * 1000;
    const mine = state.me && m.user_id === state.me.id;
    const div = el('div', 'msg' + (head ? ' head' : '') + (mine ? ' mine' : ''));
    div.title = fmtDate(d) + ' ' + fmtTime(d);
    if (head) {
      const meta = el('div', 'msg-meta');
      const u = state.users.get(m.user_id);
      meta.append(el('span', 'msg-name', u ? u.display_name : m.user_name), el('span', 'msg-time', fmtTime(d)));
      div.append(meta);
    }
    if (m.body) {
      const body = el('div', 'msg-body');
      appendLinkified(body, m.body);
      div.append(body);
    }
    if (m.file) {
      if (m.file.type.startsWith('image/')) {
        const a = el('a');
        a.href = m.file.url;
        a.target = '_blank';
        const img = el('img', 'msg-img');
        img.src = m.file.url;
        img.alt = m.file.name;
        img.loading = 'lazy';
        img.addEventListener('load', () => { if (scroll !== 'keep' && atBottomNow()) box.scrollTop = box.scrollHeight; }, { once: true });
        a.append(img);
        div.append(a);
      } else {
        const a = el('a', 'msg-file', `📄 ${m.file.name} (${fmtSize(m.file.size)})`);
        a.href = m.file.url;
        a.download = m.file.name;
        div.append(a);
      }
    }
    if (mine || (state.me && state.me.is_admin)) {
      if (isTouch) {
        // スマホでは長押しで削除
        div.addEventListener('contextmenu', (e) => {
          if (e.target.closest('a')) return;
          e.preventDefault();
          deleteMessage(m.id);
        });
      } else {
        const del = el('button', 'msg-del', '削除');
        del.type = 'button';
        del.addEventListener('click', () => deleteMessage(m.id));
        div.append(del);
      }
    }
    frag.append(div);
    prev = m;
  }
  box.replaceChildren(frag);

  if (scroll === 'bottom' || (scroll === 'auto' && atBottom)) {
    box.scrollTop = box.scrollHeight;
  } else if (scroll === 'keep') {
    box.scrollTop = box.scrollHeight - fromBottom;
  }
}

function atBottomNow() {
  const box = $('#messages');
  return box.scrollHeight - box.scrollTop - box.clientHeight < 400;
}

async function deleteMessage(id) {
  if (!confirm('このメッセージを削除しますか？')) return;
  try {
    await api('DELETE', `/api/messages/${id}`);
  } catch (err) {
    alert(err.message);
  }
}

// ---------- 送信 ----------

const input = $('#input');
if (isTouch) input.placeholder = 'メッセージ';

function autosize() {
  input.style.height = 'auto';
  input.style.height = Math.min(input.scrollHeight, window.innerHeight * 0.4) + 'px';
}
input.addEventListener('input', autosize);

input.addEventListener('keydown', (e) => {
  // IME変換確定のEnterでは送信しない
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing && e.keyCode !== 229) {
    // スマホでは改行を優先(送信ボタンで送る)
    if (isTouch) return;
    e.preventDefault();
    $('#composer').requestSubmit();
  }
});

function setFile(file) {
  state.file = file;
  $('#attach-preview').classList.toggle('hidden', !file);
  $('#attach-name').textContent = file ? `📎 ${file.name} (${fmtSize(file.size)})` : '';
  if (!file) $('#file-input').value = '';
}

$('#file-input').addEventListener('change', (e) => setFile(e.target.files[0] || null));
$('#attach-clear').addEventListener('click', () => setFile(null));

// クリップボードの画像を貼り付けで添付
input.addEventListener('paste', (e) => {
  const item = [...(e.clipboardData?.items || [])].find((i) => i.kind === 'file');
  if (item) {
    const f = item.getAsFile();
    if (f) {
      e.preventDefault();
      const ext = (f.type.split('/')[1] || 'png').replace('jpeg', 'jpg');
      setFile(new File([f], f.name && f.name !== 'image.png' ? f.name : `paste-${Date.now()}.${ext}`, { type: f.type }));
    }
  }
});

// ドラッグ&ドロップで添付
const mainEl = document.querySelector('.main');
mainEl.addEventListener('dragover', (e) => { if (e.dataTransfer.types.includes('Files')) e.preventDefault(); });
mainEl.addEventListener('drop', (e) => {
  if (e.dataTransfer.files.length) {
    e.preventDefault();
    setFile(e.dataTransfer.files[0]);
  }
});

$('#composer').addEventListener('submit', async (e) => {
  e.preventDefault();
  const text = input.value;
  if (!text.trim() && !state.file) return;
  const btn = $('#send-btn');
  btn.disabled = true;
  const fd = new FormData();
  fd.append('body', text);
  if (state.file) fd.append('file', state.file);
  try {
    const m = await api('POST', `/api/rooms/${state.roomId}/messages`, fd);
    input.value = '';
    autosize();
    setFile(null);
    onMessage(m); // WS より先に返ってきた場合も即表示(重複はIDで除外)
  } catch (err) {
    if (err.status === 401) logoutLocal();
    else alert(err.message);
  } finally {
    btn.disabled = false;
    input.focus();
  }
});

// ---------- 通知 ----------

function updateTitle() {
  let n = 0;
  let any = false;
  for (const [id, v] of state.unread) {
    if (id === state.roomId) continue;
    any = true;
    n += v > 0 ? v : 0;
  }
  $('#menu-btn').classList.toggle('has-unread', any);
  const room = state.rooms.get(state.roomId);
  document.title = (n ? `(${n}) ` : '') + (room ? `#${room.name} - ` : '') + 'チャット';
}

// ---------- プッシュ通知(アプリを閉じていても届く) ----------

const pushSupported = 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

function b64ToBytes(b64) {
  const pad = '='.repeat((4 - (b64.length % 4)) % 4);
  const raw = atob((b64 + pad).replace(/-/g, '+').replace(/_/g, '/'));
  return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

// ask=false: 既に許可済みなら黙って購読をサーバーに登録(起動のたびに実行)
// ask=true : 許可ダイアログを出す(ボタン操作から呼ぶ)
async function setupPush(ask) {
  if (!pushSupported || !state.me) return false;
  if (Notification.permission === 'denied') return false;
  if (Notification.permission === 'default') {
    if (!ask) return false;
    if (await Notification.requestPermission() !== 'granted') return false;
  }
  if (!ask && localStorage.getItem('push') === 'off') return false;
  try {
    const reg = await navigator.serviceWorker.ready;
    let sub = await reg.pushManager.getSubscription();
    if (!sub) {
      const { key } = await api('GET', '/api/push/key');
      sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: b64ToBytes(key) });
    }
    await api('POST', '/api/push/subscribe', sub.toJSON());
    localStorage.setItem('push', 'on');
    return true;
  } catch (err) {
    console.warn('push setup failed', err);
    return false;
  }
}

async function disablePush() {
  localStorage.setItem('push', 'off');
  if (!pushSupported) return;
  try {
    const reg = await navigator.serviceWorker.getRegistration();
    const sub = reg && await reg.pushManager.getSubscription();
    if (sub) {
      await api('DELETE', '/api/push/subscribe', { endpoint: sub.endpoint }).catch(() => {});
      await sub.unsubscribe();
    }
  } catch (_) { /* ignore */ }
}

const pushOn = () => pushSupported && Notification.permission === 'granted' && localStorage.getItem('push') === 'on';

function updateNotifyBtn() {
  const btn = $('#notify-btn');
  if (!pushSupported) {
    btn.textContent = 'この環境は通知に対応していません';
    btn.disabled = true;
  } else if (Notification.permission === 'denied') {
    btn.textContent = '通知がブロックされています';
    btn.disabled = true;
    $('#notify-help').classList.remove('hidden');
  } else {
    btn.textContent = pushOn() ? '通知をオフにする' : '通知をオンにする';
  }
}

$('#notify-btn').addEventListener('click', async () => {
  if (pushOn()) {
    await disablePush();
    $('#settings-msg').textContent = 'この端末への通知をオフにしました';
  } else if (await setupPush(true)) {
    $('#settings-msg').textContent = '通知をオンにしました';
  } else {
    $('#settings-msg').textContent = '通知を有効にできませんでした';
  }
  updateNotifyBtn();
  updateBanner();
});

// ---------- インストール・案内バナー ----------

let installPrompt = null;
window.addEventListener('beforeinstallprompt', (e) => {
  e.preventDefault();
  installPrompt = e;
  updateBanner();
});
window.addEventListener('appinstalled', () => { installPrompt = null; updateBanner(); });

async function doInstall() {
  if (!installPrompt) return;
  installPrompt.prompt();
  await installPrompt.userChoice;
  installPrompt = null;
  updateBanner();
}

function updateBanner() {
  const banner = $('#banner');
  const dismissed = (k) => localStorage.getItem('dismiss:' + k) === '1';
  let kind = null;
  if (installPrompt && !isStandalone && !dismissed('install')) kind = 'install';
  else if (pushSupported && Notification.permission === 'default' && !dismissed('push')) kind = 'push';
  banner.classList.toggle('hidden', !kind);
  banner.dataset.kind = kind || '';
  if (kind === 'install') {
    $('#banner-text').textContent = 'ホーム画面に追加すると、アプリとして使えます';
    $('#banner-btn').textContent = 'インストール';
  } else if (kind === 'push') {
    $('#banner-text').textContent = '新着メッセージを通知で受け取りましょう';
    $('#banner-btn').textContent = '通知をオン';
  }
  $('#install-btn').classList.toggle('hidden', !installPrompt);
}

$('#banner-btn').addEventListener('click', async () => {
  if ($('#banner').dataset.kind === 'install') await doInstall();
  else await setupPush(true);
  updateBanner();
});
$('#banner-close').addEventListener('click', () => {
  localStorage.setItem('dismiss:' + $('#banner').dataset.kind, '1');
  updateBanner();
});
$('#install-btn').addEventListener('click', doInstall);

// ---------- Service Worker ----------

if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/sw.js').catch((err) => console.warn('sw register failed', err));
  // 通知をタップしたとき、開いているアプリでそのルームを表示
  navigator.serviceWorker.addEventListener('message', (e) => {
    if (e.data && e.data.type === 'open-room' && state.me && state.rooms.has(e.data.room_id)) {
      selectRoom(e.data.room_id);
      closeSidebar();
    }
  });
}

// ---------- 設定 ----------

$('#settings-btn').addEventListener('click', () => {
  updateNotifyBtn();
  $('#name-form [name=display_name]').value = state.me.display_name;
  $('#settings-msg').textContent = '';
  $('#invite-out').classList.add('hidden');
  $('#settings').showModal();
});

$('#name-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  try {
    state.me = await api('PATCH', '/api/me', { display_name: new FormData(e.target).get('display_name') });
    $('#me-name').textContent = state.me.display_name;
    $('#settings-msg').textContent = '表示名を変更しました';
  } catch (err) {
    $('#settings-msg').textContent = err.message;
  }
});

$('#pw-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const f = new FormData(e.target);
  try {
    await api('PATCH', '/api/me', { current_password: f.get('current_password'), new_password: f.get('new_password') });
    e.target.reset();
    $('#settings-msg').textContent = 'パスワードを変更しました(他の端末はログアウトされます)';
    // セッションが作り直されたので、この端末の通知を登録し直す
    setupPush(false);
  } catch (err) {
    $('#settings-msg').textContent = err.message;
  }
});

$('#invite-btn').addEventListener('click', async () => {
  try {
    const r = await api('POST', '/api/invites');
    const out = $('#invite-out');
    out.value = `${location.origin}/#invite=${r.code}`;
    out.classList.remove('hidden');
    out.select();
    $('#settings-msg').textContent = `招待リンクを発行しました(${r.expires_in_days}日間有効・1回限り)。相手に送ってください。`;
    if (navigator.share) {
      // Android ではLINE・メールなどの共有画面を出す
      navigator.share({ title: 'チャットへの招待', text: '登録用リンクです(1回限り)', url: out.value }).catch(() => {});
    } else {
      navigator.clipboard?.writeText(out.value).catch(() => {});
    }
  } catch (err) {
    $('#settings-msg').textContent = err.message;
  }
});

$('#logout-btn').addEventListener('click', async () => {
  await disablePush();
  localStorage.removeItem('push'); // 次にログインしたら許可済みなら自動で再登録
  try { await api('POST', '/api/logout'); } catch (_) { /* ignore */ }
  $('#settings').close();
  logoutLocal();
});

function logoutLocal() {
  state.me = null;
  if (state.ws) { state.ws.onclose = null; state.ws.close(); state.ws = null; }
  state.roomId = null;
  showAuth('login');
}

// ---------- スマホ用サイドバー ----------

// Android の戻るボタンでサイドバーを閉じられるよう履歴を1つ積む
$('#menu-btn').addEventListener('click', () => {
  $('#app').classList.add('side-open');
  history.pushState({ side: true }, '');
});
$('#backdrop').addEventListener('click', closeSidebar);
function closeSidebar() {
  if (!$('#app').classList.contains('side-open')) return;
  $('#app').classList.remove('side-open');
  if (history.state && history.state.side) history.back();
}
window.addEventListener('popstate', () => $('#app').classList.remove('side-open'));

init();
