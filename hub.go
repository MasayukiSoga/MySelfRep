package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Hub は接続中の全クライアントにイベントを配信する。
// 少人数前提なので、全ユーザーが全ルームのイベントを受け取る単純な構成。
type Hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

type client struct {
	userID  int64
	send    chan []byte
	visible bool // アプリ(画面)が前面に表示されているか。クライアントから通知される
}

type Event struct {
	Type    string   `json:"type"`
	Message *Message `json:"message,omitempty"`
	Room    *Room    `json:"room,omitempty"`
	User    *User    `json:"user,omitempty"`
	ID      int64    `json:"id,omitempty"`
	RoomID  int64    `json:"room_id,omitempty"`
	Online  []int64  `json:"online,omitempty"`
}

func NewHub() *Hub {
	return &Hub{clients: map[*client]struct{}{}}
}

func (h *Hub) Broadcast(ev Event) {
	b, err := json.Marshal(ev)
	if err != nil {
		log.Printf("hub: marshal: %v", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c.send <- b:
		default:
			// 受信が追いつかないクライアントは切断する(再接続で復帰する)
			delete(h.clients, c)
			close(c.send)
		}
	}
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	h.broadcastPresence()
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
	h.mu.Unlock()
	h.broadcastPresence()
}

// DisconnectUser はユーザー削除時などに該当ユーザーの接続をすべて切る。
func (h *Hub) DisconnectUser(userID int64) {
	h.mu.Lock()
	for c := range h.clients {
		if c.userID == userID {
			delete(h.clients, c)
			close(c.send)
		}
	}
	h.mu.Unlock()
	h.broadcastPresence()
}

func (h *Hub) OnlineUsers() []int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	seen := map[int64]bool{}
	ids := []int64{}
	for c := range h.clients {
		if !seen[c.userID] {
			seen[c.userID] = true
			ids = append(ids, c.userID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// VisibleUsers はアプリを前面に表示しているユーザーの集合を返す(プッシュ通知の抑制用)。
func (h *Hub) VisibleUsers() map[int64]bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := map[int64]bool{}
	for c := range h.clients {
		if c.visible {
			m[c.userID] = true
		}
	}
	return m
}

func (h *Hub) setVisible(c *client, v bool) {
	h.mu.Lock()
	c.visible = v
	h.mu.Unlock()
}

func (h *Hub) broadcastPresence() {
	online := h.OnlineUsers()
	if online == nil {
		online = []int64{}
	}
	h.Broadcast(Event{Type: "presence", Online: online})
}

// serveWS は認証済みユーザーの WebSocket 接続を処理する。
// メッセージ送信などは REST API で行い、WS は主にサーバーからの配信に使う。
// クライアントからは表示状態 {"type":"visibility","visible":true|false} だけを受け取る。
func (h *Hub) serveWS(w http.ResponseWriter, r *http.Request, u *User) {
	// Origin が Host と一致しない接続は websocket.Accept が拒否する(CSRF対策)
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(4096)

	c := &client{userID: u.ID, send: make(chan []byte, 64)}
	h.add(c)
	defer h.remove(c)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go func() {
		defer cancel()
		for {
			_, b, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var in struct {
				Type    string `json:"type"`
				Visible bool   `json:"visible"`
			}
			if json.Unmarshal(b, &in) == nil && in.Type == "visibility" {
				h.setVisible(c, in.Visible)
			}
		}
	}()

	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case b, ok := <-c.send:
			if !ok {
				conn.Close(websocket.StatusPolicyViolation, "disconnected")
				return
			}
			wctx, wcancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Write(wctx, websocket.MessageText, b)
			wcancel()
			if err != nil {
				return
			}
		case <-ping.C:
			pctx, pcancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Ping(pctx)
			pcancel()
			if err != nil {
				return
			}
		}
	}
}
