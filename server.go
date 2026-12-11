package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed web
var webFS embed.FS

const (
	cookieName     = "chat_session"
	maxBodyRunes   = 4000
	maxNameRunes   = 32
	minPasswordLen = 8
	inviteTTL      = 7 * 24 * time.Hour
)

var loginNameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{2,32}$`)

type Server struct {
	store        *Store
	hub          *Hub
	pusher       *Pusher
	uploadDir    string
	maxUpload    int64
	trustProxy   bool
	insecurePush bool // テスト用: http の購読先を許可
	limiter      *rateLimiter
}

func init() {
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

type ctxKey struct{}

func NewServer(store *Store, uploadDir string, maxUpload int64, trustProxy bool, pushSubject string) (*Server, error) {
	pusher, err := NewPusher(store, pushSubject)
	if err != nil {
		return nil, err
	}
	return &Server{
		store:      store,
		hub:        NewHub(),
		pusher:     pusher,
		uploadDir:  uploadDir,
		maxUpload:  maxUpload,
		trustProxy: trustProxy,
		limiter:    newRateLimiter(10, 15*time.Minute),
	}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	static, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(static))
	mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 更新がすぐ反映されるよう毎回検証させる(オフライン時は Service Worker のキャッシュを使う)
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}))

	mux.HandleFunc("POST /api/login", s.handleLogin)
	mux.HandleFunc("POST /api/register", s.handleRegister)
	mux.HandleFunc("POST /api/logout", s.handleLogout)

	mux.HandleFunc("GET /api/me", s.auth(s.handleMe))
	mux.HandleFunc("PATCH /api/me", s.auth(s.handleUpdateMe))
	mux.HandleFunc("GET /api/users", s.auth(s.handleUsers))
	mux.HandleFunc("GET /api/rooms", s.auth(s.handleRooms))
	mux.HandleFunc("POST /api/rooms", s.auth(s.handleCreateRoom))
	mux.HandleFunc("GET /api/rooms/{id}/messages", s.auth(s.handleMessages))
	mux.HandleFunc("POST /api/rooms/{id}/messages", s.auth(s.handlePostMessage))
	mux.HandleFunc("DELETE /api/messages/{id}", s.auth(s.handleDeleteMessage))
	mux.HandleFunc("POST /api/invites", s.auth(s.handleCreateInvite))
	mux.HandleFunc("GET /api/push/key", s.auth(s.handlePushKey))
	mux.HandleFunc("POST /api/push/subscribe", s.auth(s.handlePushSubscribe))
	mux.HandleFunc("DELETE /api/push/subscribe", s.auth(s.handlePushUnsubscribe))
	mux.HandleFunc("GET /files/{name}", s.auth(s.handleFile))
	mux.HandleFunc("GET /ws", s.auth(func(w http.ResponseWriter, r *http.Request, u *User) {
		s.hub.serveWS(w, r, u)
	}))

	return s.securityHeaders(s.checkOrigin(mux))
}

// ---- ミドルウェア ----

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// checkOrigin は状態を変更するリクエストが同一オリジンから来たことを確認する(CSRF対策)。
func (s *Server) checkOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if o := r.Header.Get("Origin"); o != "" {
				u, err := url.Parse(o)
				if err != nil || u.Host != r.Host {
					httpError(w, http.StatusForbidden, "cross-origin request rejected")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) auth(h func(http.ResponseWriter, *http.Request, *User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			httpError(w, http.StatusUnauthorized, "login required")
			return
		}
		u, err := s.store.SessionUser(c.Value)
		if err != nil {
			if !errors.Is(err, ErrNotFound) {
				log.Printf("session lookup: %v", err)
			}
			httpError(w, http.StatusUnauthorized, "login required")
			return
		}
		h(w, r, u)
	}
}

// ---- ヘルパー ----

func httpError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(v)
}

func (s *Server) clientIP(r *http.Request) string {
	if s.trustProxy {
		// リバースプロキシ(Caddy等)が末尾に追加した値を使う
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) isHTTPS(r *http.Request) bool {
	return r.TLS != nil || (s.trustProxy && r.Header.Get("X-Forwarded-Proto") == "https")
}

func (s *Server) setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL / time.Second),
		HttpOnly: true,
		Secure:   s.isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func validDisplayName(n string) bool {
	c := utf8.RuneCountInString(n)
	return c >= 1 && c <= maxNameRunes && !strings.ContainsAny(n, "\r\n\t")
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

// ---- 認証 ----

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if !s.limiter.allow(ip) {
		httpError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var req struct{ Name, Password string }
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid request")
		return
	}
	u, err := s.store.Authenticate(strings.TrimSpace(req.Name), req.Password)
	if err != nil {
		s.limiter.fail(ip)
		if errors.Is(err, ErrBadPassword) {
			httpError(w, http.StatusUnauthorized, "ユーザー名またはパスワードが違います")
		} else {
			log.Printf("login: %v", err)
			httpError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	token, err := s.store.CreateSession(u.ID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.setSessionCookie(w, r, token)
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if !s.limiter.allow(ip) {
		httpError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var req struct {
		Invite      string `json:"invite"`
		Name        string `json:"name"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
	}
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid request")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	if req.DisplayName == "" {
		req.DisplayName = req.Name
	}
	switch {
	case !loginNameRe.MatchString(req.Name):
		httpError(w, http.StatusBadRequest, "ユーザー名は半角英数字と _ . - で2〜32文字にしてください")
		return
	case !validDisplayName(req.DisplayName):
		httpError(w, http.StatusBadRequest, "表示名は1〜32文字にしてください")
		return
	case len(req.Password) < minPasswordLen:
		httpError(w, http.StatusBadRequest, "パスワードは8文字以上にしてください")
		return
	}
	u, err := s.store.RegisterWithInvite(strings.TrimSpace(req.Invite), req.Name, req.DisplayName, req.Password)
	switch {
	case errors.Is(err, ErrInvalidInvite):
		s.limiter.fail(ip)
		httpError(w, http.StatusBadRequest, "招待コードが無効か、使用済み・期限切れです")
		return
	case errors.Is(err, ErrNameTaken):
		httpError(w, http.StatusConflict, "そのユーザー名は使われています")
		return
	case err != nil:
		log.Printf("register: %v", err)
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	token, err := s.store.CreateSession(u.ID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.setSessionCookie(w, r, token)
	s.hub.Broadcast(Event{Type: "user", User: u})
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, u *User) {
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleUpdateMe(w http.ResponseWriter, r *http.Request, u *User) {
	var req struct {
		DisplayName     *string `json:"display_name"`
		CurrentPassword string  `json:"current_password"`
		NewPassword     string  `json:"new_password"`
	}
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if req.NewPassword != "" {
		if len(req.NewPassword) < minPasswordLen {
			httpError(w, http.StatusBadRequest, "パスワードは8文字以上にしてください")
			return
		}
		if !s.store.CheckPassword(u.ID, req.CurrentPassword) {
			httpError(w, http.StatusForbidden, "現在のパスワードが違います")
			return
		}
		if err := s.store.SetPassword(u.ID, req.NewPassword); err != nil {
			httpError(w, http.StatusInternalServerError, "internal error")
			return
		}
		// 全セッションが消えたので、このブラウザ用に新しいセッションを発行する
		token, err := s.store.CreateSession(u.ID)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "internal error")
			return
		}
		s.setSessionCookie(w, r, token)
	}
	if req.DisplayName != nil {
		dn := strings.TrimSpace(*req.DisplayName)
		if !validDisplayName(dn) {
			httpError(w, http.StatusBadRequest, "表示名は1〜32文字にしてください")
			return
		}
		if err := s.store.SetDisplayName(u.ID, dn); err != nil {
			httpError(w, http.StatusInternalServerError, "internal error")
			return
		}
		u.DisplayName = dn
		s.hub.Broadcast(Event{Type: "user", User: u})
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request, _ *User) {
	users, err := s.store.Users()
	if err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users, "online": s.hub.OnlineUsers()})
}

func (s *Server) handleCreateInvite(w http.ResponseWriter, r *http.Request, u *User) {
	if !u.IsAdmin {
		httpError(w, http.StatusForbidden, "管理者のみ招待コードを発行できます")
		return
	}
	code, err := s.store.CreateInvite(inviteTTL)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": code, "expires_in_days": int(inviteTTL.Hours() / 24)})
}

// ---- ルーム・メッセージ ----

func (s *Server) handleRooms(w http.ResponseWriter, r *http.Request, _ *User) {
	rooms, err := s.store.Rooms()
	if err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, rooms)
}

func (s *Server) handleCreateRoom(w http.ResponseWriter, r *http.Request, u *User) {
	var req struct{ Name string }
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid request")
		return
	}
	name := strings.TrimSpace(req.Name)
	if !validDisplayName(name) {
		httpError(w, http.StatusBadRequest, "ルーム名は1〜32文字にしてください")
		return
	}
	room, err := s.store.CreateRoom(name, u.ID)
	if errors.Is(err, ErrNameTaken) {
		httpError(w, http.StatusConflict, "同じ名前のルームがあります")
		return
	}
	if err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.hub.Broadcast(Event{Type: "room", Room: room})
	writeJSON(w, http.StatusOK, room)
}

func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request, _ *User) {
	roomID, ok := pathID(r)
	if !ok || !s.store.RoomExists(roomID) {
		httpError(w, http.StatusNotFound, "room not found")
		return
	}
	before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	msgs, err := s.store.Messages(roomID, before, limit)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, msgs)
}

// handlePostMessage は multipart/form-data (body, file) または JSON ({"body":...}) を受け付ける。
func (s *Server) handlePostMessage(w http.ResponseWriter, r *http.Request, u *User) {
	roomID, ok := pathID(r)
	roomName, exists := s.store.RoomName(roomID)
	if !ok || !exists {
		httpError(w, http.StatusNotFound, "room not found")
		return
	}

	var body string
	var file *File
	var storedAs string

	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if ct == "multipart/form-data" {
		r.Body = http.MaxBytesReader(w, r.Body, s.maxUpload+64<<10)
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			httpError(w, http.StatusRequestEntityTooLarge, "ファイルが大きすぎます")
			return
		}
		defer r.MultipartForm.RemoveAll()
		body = r.FormValue("body")
		if f, hdr, err := r.FormFile("file"); err == nil {
			defer f.Close()
			if hdr.Size > s.maxUpload {
				httpError(w, http.StatusRequestEntityTooLarge, "ファイルが大きすぎます")
				return
			}
			saved, info, err := s.saveUpload(f, hdr.Filename)
			if err != nil {
				log.Printf("upload: %v", err)
				httpError(w, http.StatusInternalServerError, "アップロードに失敗しました")
				return
			}
			storedAs, file = saved, info
		}
	} else {
		var req struct{ Body string }
		if err := readJSON(r, &req); err != nil {
			httpError(w, http.StatusBadRequest, "invalid request")
			return
		}
		body = req.Body
	}

	body = strings.TrimRight(body, " \t\r\n")
	if body == "" && file == nil {
		httpError(w, http.StatusBadRequest, "メッセージが空です")
		return
	}
	if utf8.RuneCountInString(body) > maxBodyRunes || !utf8.ValidString(body) {
		s.removeUpload(storedAs)
		httpError(w, http.StatusBadRequest, "メッセージが長すぎます")
		return
	}
	msg, err := s.store.AddMessage(roomID, u.ID, body, file, storedAs)
	if err != nil {
		s.removeUpload(storedAs)
		log.Printf("add message: %v", err)
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.hub.Broadcast(Event{Type: "message", Message: msg})
	s.pusher.Notify(msg, roomName, s.hub.VisibleUsers())
	writeJSON(w, http.StatusOK, msg)
}

func (s *Server) handleDeleteMessage(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := pathID(r)
	if !ok {
		httpError(w, http.StatusNotFound, "not found")
		return
	}
	msg, err := s.store.Message(id)
	if errors.Is(err, ErrNotFound) {
		httpError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if msg.UserID != u.ID && !u.IsAdmin {
		httpError(w, http.StatusForbidden, "自分のメッセージのみ削除できます")
		return
	}
	if err := s.store.DeleteMessage(id); err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.removeUpload(msg.storedAs)
	s.hub.Broadcast(Event{Type: "deleted", ID: id, RoomID: msg.RoomID})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- プッシュ通知 ----

func (s *Server) handlePushKey(w http.ResponseWriter, r *http.Request, _ *User) {
	writeJSON(w, http.StatusOK, map[string]string{"key": s.pusher.PublicKey()})
}

func (s *Server) handlePushSubscribe(w http.ResponseWriter, r *http.Request, u *User) {
	var sub PushSub
	if err := readJSON(r, &sub); err != nil || sub.Keys.P256dh == "" || sub.Keys.Auth == "" {
		httpError(w, http.StatusBadRequest, "invalid subscription")
		return
	}
	if !validPushEndpoint(sub.Endpoint, s.insecurePush) {
		httpError(w, http.StatusBadRequest, "invalid endpoint")
		return
	}
	c, err := r.Cookie(cookieName)
	if err != nil {
		httpError(w, http.StatusUnauthorized, "login required")
		return
	}
	if err := s.store.SavePushSub(u.ID, c.Value, &sub); err != nil {
		log.Printf("save push subscription: %v", err)
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handlePushUnsubscribe(w http.ResponseWriter, r *http.Request, u *User) {
	var req struct{ Endpoint string }
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if err := s.store.DeletePushSub(u.ID, req.Endpoint); err != nil {
		httpError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- ファイル ----

var storedNameRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

func (s *Server) saveUpload(src io.Reader, origName string) (string, *File, error) {
	name := randomHex(16)
	dst, err := os.OpenFile(filepath.Join(s.uploadDir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return "", nil, err
	}
	// 先頭512バイトで種類を判定
	head := make([]byte, 512)
	n, _ := io.ReadFull(src, head)
	head = head[:n]
	ctype := http.DetectContentType(head)
	size, err := io.Copy(dst, io.MultiReader(bytes.NewReader(head), src))
	if cerr := dst.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(filepath.Join(s.uploadDir, name))
		return "", nil, err
	}
	origName = filepath.Base(strings.ReplaceAll(origName, "\\", "/"))
	if origName == "." || origName == "/" || origName == "" {
		origName = "file"
	}
	if utf8.RuneCountInString(origName) > 100 {
		origName = string([]rune(origName)[:100])
	}
	return name, &File{URL: "/files/" + name, Name: origName, Type: ctype, Size: size}, nil
}

func (s *Server) removeUpload(storedAs string) {
	if storedAs != "" && storedNameRe.MatchString(storedAs) {
		os.Remove(filepath.Join(s.uploadDir, storedAs))
	}
}

func (s *Server) handleFile(w http.ResponseWriter, r *http.Request, _ *User) {
	name := r.PathValue("name")
	if !storedNameRe.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	origName, ctype, ok := s.store.FileAccessible(name)
	if !ok {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(s.uploadDir, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	// 安全に表示できる画像以外はダウンロード扱いにする(HTML等の埋め込み実行を防ぐ)
	disp := "attachment"
	switch ctype {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		disp = "inline"
	default:
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disp, map[string]string{"filename": origName}))
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(w, r, "", st.ModTime(), f)
}

// ---- レート制限 ----

type rateLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string]*rateEntry
}

type rateEntry struct {
	count int
	reset time.Time
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{max: max, window: window, hits: map[string]*rateEntry{}}
}

func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.hits[key]
	if !ok || time.Now().After(e.reset) {
		return true
	}
	return e.count < l.max
}

func (l *rateLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	e, ok := l.hits[key]
	if !ok || now.After(e.reset) {
		e = &rateEntry{reset: now.Add(l.window)}
		l.hits[key] = e
	}
	e.count++
	// 古いエントリを掃除
	if len(l.hits) > 10000 {
		for k, v := range l.hits {
			if now.After(v.reset) {
				delete(l.hits, k)
			}
		}
	}
}
