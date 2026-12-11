package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// fakeDevice はブラウザ側の購読鍵を持ち、受け取ったプッシュを復号する。
type fakeDevice struct {
	name string
	priv *ecdh.PrivateKey
	auth []byte
}

func newFakeDevice(t *testing.T, name string) *fakeDevice {
	priv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)
	return &fakeDevice{name: name, priv: priv, auth: auth}
}

func (d *fakeDevice) subscription(base string) map[string]any {
	b64 := base64.RawURLEncoding.EncodeToString
	return map[string]any{
		"endpoint": base + "/push/" + d.name,
		"keys": map[string]string{
			"p256dh": b64(d.priv.PublicKey().Bytes()),
			"auth":   b64(d.auth),
		},
	}
}

// decrypt は RFC 8291 (aes128gcm) のペイロードを復号する。
func (d *fakeDevice) decrypt(t *testing.T, body []byte) []byte {
	t.Helper()
	salt := body[:16]
	_ = binary.BigEndian.Uint32(body[16:20])
	idlen := int(body[20])
	asPub := body[21 : 21+idlen]
	ct := body[21+idlen:]

	pub, err := ecdh.P256().NewPublicKey(asPub)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := d.priv.ECDH(pub)
	if err != nil {
		t.Fatal(err)
	}
	info := append(append([]byte("WebPush: info\x00"), d.priv.PublicKey().Bytes()...), asPub...)
	ikm, _ := hkdf.Key(sha256.New, secret, d.auth, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	// 末尾のパディング(0x02 + 0x00...)を除去
	i := len(pt) - 1
	for i >= 0 && pt[i] == 0 {
		i--
	}
	if i < 0 || pt[i] != 0x02 {
		t.Fatalf("bad padding delimiter")
	}
	return pt[:i]
}

type received struct {
	device string
	header http.Header
	body   []byte
}

func TestPushNotifications(t *testing.T) {
	e := newTestEnv(t)
	e.store.CreateUser("alice", "アリス", "password1", false)
	e.store.CreateUser("bob", "ボブ", "password2", false)
	alice := e.login("alice", "password1")
	bob := e.login("bob", "password2")

	got := make(chan received, 10)
	var mu sync.Mutex
	status := map[string]int{}
	push := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		name := strings.TrimPrefix(r.URL.Path, "/push/")
		got <- received{device: name, header: r.Header.Clone(), body: b}
		mu.Lock()
		code := status[name]
		mu.Unlock()
		if code != 0 {
			w.WriteHeader(code)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer push.Close()

	next := func() received {
		t.Helper()
		select {
		case r := <-got:
			return r
		case <-time.After(5 * time.Second):
			t.Fatal("push not received")
		}
		return received{}
	}

	var key struct{ Key string }
	json.Unmarshal(e.do(alice, "GET", "/api/push/key", nil, 200), &key)
	if key.Key == "" {
		t.Fatal("empty vapid key")
	}

	aliceDev := newFakeDevice(t, "alice")
	bobDev := newFakeDevice(t, "bob")
	e.do(alice, "POST", "/api/push/subscribe", aliceDev.subscription(push.URL), 200)
	e.do(bob, "POST", "/api/push/subscribe", bobDev.subscription(push.URL), 200)

	// alice の投稿は bob にだけ届く
	e.do(alice, "POST", "/api/rooms/1/messages", map[string]string{"body": "明日は\n10時集合です"}, 200)
	r := next()
	if r.device != "bob" {
		t.Fatalf("pushed to %s, want bob", r.device)
	}
	if !strings.HasPrefix(r.header.Get("Authorization"), "vapid t=") || !strings.Contains(r.header.Get("Authorization"), "k="+key.Key) {
		t.Fatalf("authorization = %q", r.header.Get("Authorization"))
	}
	if r.header.Get("Content-Encoding") != "aes128gcm" || r.header.Get("TTL") == "" {
		t.Fatalf("headers = %v", r.header)
	}
	var p pushPayload
	if err := json.Unmarshal(bobDev.decrypt(t, r.body), &p); err != nil {
		t.Fatal(err)
	}
	if p.Sender != "アリス" || p.Text != "明日は 10時集合です" || p.Room != "general" || p.RoomID != 1 {
		t.Fatalf("payload = %+v", p)
	}

	// bob がアプリを前面に表示していると bob には送らない
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(e.srv.URL, "http")+"/ws", &websocket.DialOptions{
		HTTPClient: bob, HTTPHeader: http.Header{"Origin": {e.srv.URL}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	conn.Write(ctx, websocket.MessageText, []byte(`{"type":"visibility","visible":true}`))
	waitFor(t, func() bool { return e.app.hub.VisibleUsers()[2] })

	e.do(alice, "POST", "/api/rooms/1/messages", map[string]string{"body": "見えてる？"}, 200)
	e.do(bob, "POST", "/api/rooms/1/messages", map[string]string{"body": "見えてます"}, 200)
	// キューは順番に処理されるので、bob 宛てが送られていれば先に届くはず
	if r := next(); r.device != "alice" {
		t.Fatalf("pushed to %s while visible", r.device)
	}

	// 背面に回ると再び送られる
	conn.Write(ctx, websocket.MessageText, []byte(`{"type":"visibility","visible":false}`))
	waitFor(t, func() bool { return !e.app.hub.VisibleUsers()[2] })

	// 画像のみの投稿は「画像」と表示、失効した購読(410)は削除される
	mu.Lock()
	status["bob"] = http.StatusGone
	mu.Unlock()
	msg := &Message{RoomID: 1, UserID: 1, UserName: "アリス", File: &File{Type: "image/png", Name: "a.png"}}
	e.app.pusher.Notify(msg, "general", nil)
	r = next()
	json.Unmarshal(bobDev.decrypt(t, r.body), &p)
	if p.Text != "📷 画像" {
		t.Fatalf("image payload = %+v", p)
	}
	waitFor(t, func() bool {
		subs, _ := e.store.PushSubsExcept(1)
		return len(subs) == 0
	})

	// ログアウトするとその端末の購読も消える
	e.do(alice, "POST", "/api/logout", nil, 200)
	subs, _ := e.store.PushSubsExcept(2)
	if len(subs) != 0 {
		t.Fatalf("subscriptions after logout: %d", len(subs))
	}
}

func TestPushSubscribeValidation(t *testing.T) {
	e := newTestEnv(t)
	e.store.CreateUser("alice", "アリス", "password1", false)
	alice := e.login("alice", "password1")
	e.do(alice, "POST", "/api/push/subscribe", map[string]any{"endpoint": "https://fcm.googleapis.com/x"}, 400)

	cases := map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc": true,
		"http://fcm.googleapis.com/fcm/send/abc":  false,
		"https://127.0.0.1/x":                     false,
		"https://[::1]/x":                         false,
		"https://localhost/x":                     false,
		"https://intranet/x":                      false,
		"not a url":                               false,
	}
	for ep, want := range cases {
		if got := validPushEndpoint(ep, false); got != want {
			t.Errorf("validPushEndpoint(%q) = %v, want %v", ep, got, want)
		}
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
