package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type testEnv struct {
	t     *testing.T
	store *Store
	app   *Server
	srv   *httptest.Server
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	st, uploads, err := openData(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	s, err := NewServer(st, uploads, 1<<20, false, "mailto:test@example.com")
	if err != nil {
		t.Fatal(err)
	}
	s.insecurePush = true
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return &testEnv{t: t, store: st, app: s, srv: ts}
}

func (e *testEnv) client() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func (e *testEnv) do(c *http.Client, method, path string, body any, want int) []byte {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	if res.StatusCode != want {
		e.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.StatusCode, want, out)
	}
	return out
}

func (e *testEnv) login(name, pw string) *http.Client {
	c := e.client()
	e.do(c, "POST", "/api/login", map[string]string{"name": name, "password": pw}, 200)
	return c
}

func TestAuthFlow(t *testing.T) {
	e := newTestEnv(t)
	if _, err := e.store.CreateUser("admin", "管理者", "password1", true); err != nil {
		t.Fatal(err)
	}
	anon := e.client()
	e.do(anon, "GET", "/api/me", nil, 401)
	e.do(anon, "POST", "/api/login", map[string]string{"name": "admin", "password": "wrong"}, 401)

	admin := e.login("admin", "password1")
	var me User
	json.Unmarshal(e.do(admin, "GET", "/api/me", nil, 200), &me)
	if me.Name != "admin" || !me.IsAdmin {
		t.Fatalf("me = %+v", me)
	}

	// 招待 → 登録
	var inv struct{ Code string }
	json.Unmarshal(e.do(admin, "POST", "/api/invites", nil, 200), &inv)
	bob := e.client()
	reg := map[string]string{"invite": inv.Code, "name": "bob", "display_name": "ボブ", "password": "password2"}
	e.do(bob, "POST", "/api/register", reg, 200)
	// 同じ招待コードは再利用できない
	reg["name"] = "carol"
	e.do(e.client(), "POST", "/api/register", reg, 400)

	// 一般ユーザーは招待を作れない
	e.do(bob, "POST", "/api/invites", nil, 403)

	// パスワード変更で他セッションは無効化され、自分のセッションは継続
	other := e.login("bob", "password2")
	e.do(bob, "PATCH", "/api/me", map[string]string{"current_password": "password2", "new_password": "password3"}, 200)
	e.do(bob, "GET", "/api/me", nil, 200)
	e.do(other, "GET", "/api/me", nil, 401)

	e.do(bob, "POST", "/api/logout", nil, 200)
	e.do(bob, "GET", "/api/me", nil, 401)
}

func TestMessagesAndRealtime(t *testing.T) {
	e := newTestEnv(t)
	e.store.CreateUser("alice", "アリス", "password1", false)
	e.store.CreateUser("bob", "ボブ", "password2", false)
	alice := e.login("alice", "password1")
	bob := e.login("bob", "password2")

	var rooms []Room
	json.Unmarshal(e.do(alice, "GET", "/api/rooms", nil, 200), &rooms)
	if len(rooms) != 1 || rooms[0].Name != "general" {
		t.Fatalf("rooms = %+v", rooms)
	}
	roomPath := "/api/rooms/1/messages"

	// bob が WS 接続
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	u := e.srv.URL
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(u, "http")+"/ws", &websocket.DialOptions{
		HTTPClient: bob,
		HTTPHeader: http.Header{"Origin": {u}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()

	readEvent := func(typ string) Event {
		t.Helper()
		for {
			_, b, err := conn.Read(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var ev Event
			json.Unmarshal(b, &ev)
			if ev.Type == typ {
				return ev
			}
		}
	}
	readEvent("presence")

	var sent Message
	json.Unmarshal(e.do(alice, "POST", roomPath, map[string]string{"body": "こんにちは"}, 200), &sent)
	ev := readEvent("message")
	if ev.Message.Body != "こんにちは" || ev.Message.UserName != "アリス" {
		t.Fatalf("event = %+v", ev.Message)
	}

	e.do(alice, "POST", roomPath, map[string]string{"body": "   "}, 400)

	// 履歴のページング
	for i := 0; i < 5; i++ {
		e.do(alice, "POST", roomPath, map[string]string{"body": "x"}, 200)
	}
	var page []Message
	json.Unmarshal(e.do(bob, "GET", roomPath+"?limit=3", nil, 200), &page)
	if len(page) != 3 || page[0].ID >= page[2].ID {
		t.Fatalf("page = %+v", page)
	}
	var older []Message
	json.Unmarshal(e.do(bob, "GET", roomPath+"?limit=10&before="+itoa(page[0].ID), nil, 200), &older)
	if len(older) != 3 || older[0].ID != sent.ID {
		t.Fatalf("older = %+v", older)
	}

	// 他人のメッセージは削除できない、自分のは削除できる
	e.do(bob, "DELETE", "/api/messages/"+itoa(sent.ID), nil, 403)
	e.do(alice, "DELETE", "/api/messages/"+itoa(sent.ID), nil, 200)
	if ev := readEvent("deleted"); ev.ID != sent.ID {
		t.Fatalf("deleted event = %+v", ev)
	}

	// ルーム作成も配信される
	e.do(bob, "POST", "/api/rooms", map[string]string{"name": "雑談"}, 200)
	if ev := readEvent("room"); ev.Room.Name != "雑談" {
		t.Fatalf("room event = %+v", ev)
	}
	e.do(bob, "POST", "/api/rooms", map[string]string{"name": "雑談"}, 409)
}

func TestUpload(t *testing.T) {
	e := newTestEnv(t)
	e.store.CreateUser("alice", "アリス", "password1", false)
	alice := e.login("alice", "password1")

	post := func(filename string, content []byte) (*http.Response, []byte) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		mw.WriteField("body", "見て")
		fw, _ := mw.CreateFormFile("file", filename)
		fw.Write(content)
		mw.Close()
		req, _ := http.NewRequest("POST", e.srv.URL+"/api/rooms/1/messages", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		res, err := alice.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, b
	}

	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 100)...)
	res, b := post("../../evil/写真.png", png)
	if res.StatusCode != 200 {
		t.Fatalf("upload: %d %s", res.StatusCode, b)
	}
	var m Message
	json.Unmarshal(b, &m)
	if m.File == nil || m.File.Name != "写真.png" || m.File.Type != "image/png" {
		t.Fatalf("file = %+v", m.File)
	}

	// ログインしていないと取得できない
	r1, _ := http.Get(e.srv.URL + m.File.URL)
	if r1.StatusCode != 401 {
		t.Fatalf("anonymous file access: %d", r1.StatusCode)
	}
	r2, _ := alice.Get(e.srv.URL + m.File.URL)
	if r2.StatusCode != 200 || r2.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("file get: %d %s", r2.StatusCode, r2.Header.Get("Content-Type"))
	}

	// HTML はダウンロード扱いになる
	res, b = post("x.html", []byte("<html><script>alert(1)</script></html>"))
	json.Unmarshal(b, &m)
	r3, _ := alice.Get(e.srv.URL + m.File.URL)
	if r3.Header.Get("Content-Type") != "application/octet-stream" || !strings.HasPrefix(r3.Header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("html served as %s / %s", r3.Header.Get("Content-Type"), r3.Header.Get("Content-Disposition"))
	}

	// 上限超過
	res, _ = post("big.bin", make([]byte, 2<<20))
	if res.StatusCode != 413 {
		t.Fatalf("big upload: %d", res.StatusCode)
	}

	// 削除するとファイルも消える
	e.do(alice, "DELETE", "/api/messages/"+itoa(m.ID), nil, 200)
	r4, _ := alice.Get(e.srv.URL + m.File.URL)
	if r4.StatusCode != 404 {
		t.Fatalf("deleted file: %d", r4.StatusCode)
	}
}

func TestCrossOriginRejected(t *testing.T) {
	e := newTestEnv(t)
	e.store.CreateUser("alice", "アリス", "password1", false)
	alice := e.login("alice", "password1")
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/rooms/1/messages", strings.NewReader(`{"body":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	res, err := alice.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 403 {
		t.Fatalf("cross-origin post: %d", res.StatusCode)
	}
}

func TestLoginRateLimit(t *testing.T) {
	e := newTestEnv(t)
	c := e.client()
	for i := 0; i < 10; i++ {
		e.do(c, "POST", "/api/login", map[string]string{"name": "x", "password": "y"}, 401)
	}
	e.do(c, "POST", "/api/login", map[string]string{"name": "x", "password": "y"}, 429)
}

func TestBackup(t *testing.T) {
	e := newTestEnv(t)
	e.store.CreateUser("alice", "アリス", "password1", false)
	dest := filepath.Join(t.TempDir(), "b.db")
	if err := e.store.Backup(dest); err != nil {
		t.Fatal(err)
	}
	st, err := OpenStore(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.Authenticate("alice", "password1"); err != nil {
		t.Fatal(err)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
