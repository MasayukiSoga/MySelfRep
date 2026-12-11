package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// ---- 保存 ----

type PushSub struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	userID int64
}

// VAPIDKeys はサーバー固有の VAPID 鍵を返す。初回は生成して保存する。
func (s *Store) VAPIDKeys() (priv, pub string, err error) {
	err = s.db.QueryRow(`SELECT a.value, b.value FROM settings a, settings b WHERE a.key = 'vapid_private' AND b.key = 'vapid_public'`).Scan(&priv, &pub)
	if err == nil {
		return priv, pub, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", "", err
	}
	priv, pub, err = webpush.GenerateVAPIDKeys()
	if err != nil {
		return "", "", err
	}
	_, err = s.db.Exec(`INSERT OR REPLACE INTO settings(key, value) VALUES('vapid_private', ?), ('vapid_public', ?)`, priv, pub)
	return priv, pub, err
}

// SavePushSub は購読を現在のセッションに紐づけて保存する。
// セッションが消える(ログアウト・期限切れ・パスワード変更)と購読も自動で消える。
func (s *Store) SavePushSub(userID int64, sessionToken string, sub *PushSub) error {
	_, err := s.db.Exec(`INSERT INTO push_subscriptions(endpoint, user_id, session_hash, p256dh, auth, created_at)
		VALUES(?,?,?,?,?,?)
		ON CONFLICT(endpoint) DO UPDATE SET user_id = excluded.user_id, session_hash = excluded.session_hash,
			p256dh = excluded.p256dh, auth = excluded.auth`,
		sub.Endpoint, userID, hashToken(sessionToken), sub.Keys.P256dh, sub.Keys.Auth, nowMs())
	return err
}

func (s *Store) DeletePushSub(userID int64, endpoint string) error {
	_, err := s.db.Exec(`DELETE FROM push_subscriptions WHERE endpoint = ? AND user_id = ?`, endpoint, userID)
	return err
}

func (s *Store) deletePushEndpoint(endpoint string) {
	s.db.Exec(`DELETE FROM push_subscriptions WHERE endpoint = ?`, endpoint)
}

// PushSubsExcept は指定ユーザー以外の全購読を返す。
func (s *Store) PushSubsExcept(userID int64) ([]PushSub, error) {
	rows, err := s.db.Query(`SELECT endpoint, user_id, p256dh, auth FROM push_subscriptions WHERE user_id != ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var subs []PushSub
	for rows.Next() {
		var p PushSub
		if err := rows.Scan(&p.Endpoint, &p.userID, &p.Keys.P256dh, &p.Keys.Auth); err != nil {
			return nil, err
		}
		subs = append(subs, p)
	}
	return subs, rows.Err()
}

// ---- 送信 ----

type Pusher struct {
	store   *Store
	priv    string
	pub     string
	subject string
	client  *http.Client
	queue   chan pushJob
}

type pushJob struct {
	msg      *Message
	roomName string
	skip     map[int64]bool // アプリを前面で開いているユーザー
}

// pushPayload は Service Worker (web/sw.js) が受け取る内容。
type pushPayload struct {
	RoomID int64  `json:"room_id"`
	Room   string `json:"room"`
	Sender string `json:"sender"`
	Text   string `json:"text"`
}

func NewPusher(store *Store, subject string) (*Pusher, error) {
	priv, pub, err := store.VAPIDKeys()
	if err != nil {
		return nil, fmt.Errorf("vapid keys: %w", err)
	}
	p := &Pusher{
		store:   store,
		priv:    priv,
		pub:     pub,
		subject: subject,
		client:  &http.Client{Timeout: 15 * time.Second},
		queue:   make(chan pushJob, 256),
	}
	go p.loop()
	return p, nil
}

func (p *Pusher) PublicKey() string { return p.pub }

// Notify は非同期でプッシュ通知を送る。キューが溢れたら捨てる(チャット本体の応答を優先)。
func (p *Pusher) Notify(msg *Message, roomName string, skip map[int64]bool) {
	select {
	case p.queue <- pushJob{msg: msg, roomName: roomName, skip: skip}:
	default:
		log.Print("push: queue full, dropping notification")
	}
}

func (p *Pusher) loop() {
	for job := range p.queue {
		p.send(job)
	}
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

func (p *Pusher) send(job pushJob) {
	subs, err := p.store.PushSubsExcept(job.msg.UserID)
	if err != nil {
		log.Printf("push: list subscriptions: %v", err)
		return
	}
	text := strings.Join(strings.Fields(job.msg.Body), " ")
	if text == "" && job.msg.File != nil {
		if strings.HasPrefix(job.msg.File.Type, "image/") {
			text = "📷 画像"
		} else {
			text = "📎 " + job.msg.File.Name
		}
	}
	payload, _ := json.Marshal(pushPayload{
		RoomID: job.msg.RoomID,
		Room:   job.roomName,
		Sender: job.msg.UserName,
		Text:   truncateRunes(text, 200),
	})
	for i := range subs {
		sub := &subs[i]
		if job.skip[sub.userID] {
			continue
		}
		p.sendOne(payload, sub)
	}
}

func (p *Pusher) sendOne(payload []byte, sub *PushSub) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ws := &webpush.Subscription{Endpoint: sub.Endpoint, Keys: webpush.Keys{P256dh: sub.Keys.P256dh, Auth: sub.Keys.Auth}}
	res, err := webpush.SendNotificationWithContext(ctx, payload, ws, &webpush.Options{
		HTTPClient:      p.client,
		Subscriber:      p.subject,
		VAPIDPublicKey:  p.pub,
		VAPIDPrivateKey: p.priv,
		TTL:             24 * 60 * 60,
		Urgency:         webpush.UrgencyHigh,
	})
	if err != nil {
		log.Printf("push: send to %s: %v", endpointHost(sub.Endpoint), err)
		return
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		// アプリのアンインストールや通知の無効化で購読が失効した
		p.store.deletePushEndpoint(sub.Endpoint)
	case res.StatusCode >= 400:
		log.Printf("push: %s responded %d", endpointHost(sub.Endpoint), res.StatusCode)
	}
}

func endpointHost(endpoint string) string {
	if u, err := url.Parse(endpoint); err == nil {
		return u.Host
	}
	return "?"
}

// validPushEndpoint はブラウザの購読先として妥当な URL か確認する。
// サーバーから任意の内部アドレスへ送信させられないよう、https かつホスト名(IP直指定・localhost以外)に限る。
// insecure はテスト用。
func validPushEndpoint(endpoint string, insecure bool) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" || len(endpoint) > 2048 {
		return false
	}
	if insecure {
		return u.Scheme == "https" || u.Scheme == "http"
	}
	host := u.Hostname()
	if u.Scheme != "https" || net.ParseIP(host) != nil || host == "localhost" || !strings.Contains(host, ".") {
		return false
	}
	return true
}
