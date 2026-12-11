package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrBadPassword   = errors.New("invalid name or password")
	ErrNameTaken     = errors.New("name already taken")
	ErrInvalidInvite = errors.New("invalid or used invite code")
)

// スマホアプリとして使うため長めにする(使うたびに自動延長)
const sessionTTL = 90 * 24 * time.Hour

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

type Store struct {
	db *sql.DB
}

type User struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	IsAdmin     bool   `json:"is_admin"`
}

type Room struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	LastMessageID int64  `json:"last_message_id"`
}

type File struct {
	URL  string `json:"url"`
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

type Message struct {
	ID        int64  `json:"id"`
	RoomID    int64  `json:"room_id"`
	UserID    int64  `json:"user_id"`
	UserName  string `json:"user_name"`
	Body      string `json:"body"`
	File      *File  `json:"file"`
	CreatedAt int64  `json:"created_at"` // unix ミリ秒
	storedAs  string // アップロード保存先ファイル名(内部用)
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id           INTEGER PRIMARY KEY,
	name         TEXT NOT NULL UNIQUE COLLATE NOCASE,
	display_name TEXT NOT NULL,
	pw_hash      TEXT NOT NULL,
	is_admin     INTEGER NOT NULL DEFAULT 0,
	created_at   INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS invites (
	code       TEXT PRIMARY KEY,
	created_at INTEGER NOT NULL,
	expires_at INTEGER NOT NULL,
	used_by    INTEGER REFERENCES users(id) ON DELETE SET NULL
);
CREATE TABLE IF NOT EXISTS rooms (
	id         INTEGER PRIMARY KEY,
	name       TEXT NOT NULL UNIQUE,
	created_by INTEGER,
	created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS messages (
	id         INTEGER PRIMARY KEY,
	room_id    INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	body       TEXT NOT NULL,
	file_store TEXT NOT NULL DEFAULT '',
	file_name  TEXT NOT NULL DEFAULT '',
	file_type  TEXT NOT NULL DEFAULT '',
	file_size  INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS messages_room_id ON messages(room_id, id);
CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS push_subscriptions (
	endpoint     TEXT PRIMARY KEY,
	user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	session_hash TEXT NOT NULL REFERENCES sessions(token_hash) ON DELETE CASCADE,
	p256dh       TEXT NOT NULL,
	auth         TEXT NOT NULL,
	created_at   INTEGER NOT NULL
);
`

func OpenStore(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// 少人数用途なので接続は1本に絞り、書き込み競合を避ける
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	s := &Store{db: db}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM rooms`).Scan(&n); err != nil {
		db.Close()
		return nil, err
	}
	if n == 0 {
		if _, err := s.CreateRoom("general", 0); err != nil {
			db.Close()
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func nowMs() int64 { return time.Now().UnixMilli() }

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// ---- ユーザー ----

func (s *Store) CreateUser(name, displayName, password string, admin bool) (*User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	res, err := s.db.Exec(`INSERT INTO users(name, display_name, pw_hash, is_admin, created_at) VALUES(?,?,?,?,?)`,
		name, displayName, string(hash), admin, nowMs())
	if isUnique(err) {
		return nil, ErrNameTaken
	}
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &User{ID: id, Name: name, DisplayName: displayName, IsAdmin: admin}, nil
}

// RegisterWithInvite は招待コードを消費してユーザーを作成する(1トランザクション)。
func (s *Store) RegisterWithInvite(code, name, displayName, password string) (*User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var exists int
	err = tx.QueryRow(`SELECT 1 FROM invites WHERE code = ? AND used_by IS NULL AND expires_at > ?`, code, nowMs()).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInvalidInvite
	}
	if err != nil {
		return nil, err
	}
	res, err := tx.Exec(`INSERT INTO users(name, display_name, pw_hash, is_admin, created_at) VALUES(?,?,?,0,?)`,
		name, displayName, string(hash), nowMs())
	if isUnique(err) {
		return nil, ErrNameTaken
	}
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	if _, err := tx.Exec(`UPDATE invites SET used_by = ? WHERE code = ?`, id, code); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &User{ID: id, Name: name, DisplayName: displayName}, nil
}

func (s *Store) Authenticate(name, password string) (*User, error) {
	var u User
	var hash string
	err := s.db.QueryRow(`SELECT id, name, display_name, is_admin, pw_hash FROM users WHERE name = ?`, name).
		Scan(&u.ID, &u.Name, &u.DisplayName, &u.IsAdmin, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		// タイミング差でユーザー有無が分からないようにダミー比較する
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return nil, ErrBadPassword
	}
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return nil, ErrBadPassword
	}
	return &u, nil
}

func (s *Store) CheckPassword(userID int64, password string) bool {
	var hash string
	if err := s.db.QueryRow(`SELECT pw_hash FROM users WHERE id = ?`, userID).Scan(&hash); err != nil {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *Store) SetPassword(userID int64, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(`UPDATE users SET pw_hash = ? WHERE id = ?`, string(hash), userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	// パスワード変更時は既存セッションをすべて無効化
	_, err = s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func (s *Store) SetDisplayName(userID int64, displayName string) error {
	_, err := s.db.Exec(`UPDATE users SET display_name = ? WHERE id = ?`, displayName, userID)
	return err
}

func (s *Store) UserByName(name string) (*User, error) {
	var u User
	err := s.db.QueryRow(`SELECT id, name, display_name, is_admin FROM users WHERE name = ?`, name).
		Scan(&u.ID, &u.Name, &u.DisplayName, &u.IsAdmin)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *Store) UserByID(id int64) (*User, error) {
	var u User
	err := s.db.QueryRow(`SELECT id, name, display_name, is_admin FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Name, &u.DisplayName, &u.IsAdmin)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *Store) Users() ([]User, error) {
	rows, err := s.db.Query(`SELECT id, name, display_name, is_admin FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.DisplayName, &u.IsAdmin); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// DeleteUser はユーザーとその投稿を削除し、削除された添付ファイルの保存名を返す。
func (s *Store) DeleteUser(id int64) ([]string, error) {
	rows, err := s.db.Query(`SELECT file_store FROM messages WHERE user_id = ? AND file_store != ''`, id)
	if err != nil {
		return nil, err
	}
	var files []string
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			rows.Close()
			return nil, err
		}
		files = append(files, f)
	}
	rows.Close()
	res, err := s.db.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return files, nil
}

// ---- セッション ----

func (s *Store) CreateSession(userID int64) (string, error) {
	token := randomHex(32)
	_, err := s.db.Exec(`INSERT INTO sessions(token_hash, user_id, expires_at) VALUES(?,?,?)`,
		hashToken(token), userID, time.Now().Add(sessionTTL).UnixMilli())
	return token, err
}

// SessionUser はトークンからユーザーを引き、期限が半分を切っていれば延長する。
func (s *Store) SessionUser(token string) (*User, error) {
	th := hashToken(token)
	var u User
	var exp int64
	err := s.db.QueryRow(`SELECT u.id, u.name, u.display_name, u.is_admin, s.expires_at
		FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token_hash = ?`, th).
		Scan(&u.ID, &u.Name, &u.DisplayName, &u.IsAdmin, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if exp <= now.UnixMilli() {
		s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, th)
		return nil, ErrNotFound
	}
	if exp-now.UnixMilli() < int64(sessionTTL/time.Millisecond)/2 {
		s.db.Exec(`UPDATE sessions SET expires_at = ? WHERE token_hash = ?`, now.Add(sessionTTL).UnixMilli(), th)
	}
	return &u, nil
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hashToken(token))
	return err
}

func (s *Store) PurgeExpired() {
	s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, nowMs())
}

// ---- 招待 ----

func (s *Store) CreateInvite(ttl time.Duration) (string, error) {
	code := randomHex(12)
	now := time.Now()
	_, err := s.db.Exec(`INSERT INTO invites(code, created_at, expires_at) VALUES(?,?,?)`,
		code, now.UnixMilli(), now.Add(ttl).UnixMilli())
	return code, err
}

// ---- ルーム ----

func (s *Store) CreateRoom(name string, createdBy int64) (*Room, error) {
	res, err := s.db.Exec(`INSERT INTO rooms(name, created_by, created_at) VALUES(?,?,?)`, name, createdBy, nowMs())
	if isUnique(err) {
		return nil, ErrNameTaken
	}
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Room{ID: id, Name: name}, nil
}

func (s *Store) Rooms() ([]Room, error) {
	rows, err := s.db.Query(`SELECT r.id, r.name, COALESCE((SELECT MAX(id) FROM messages m WHERE m.room_id = r.id), 0)
		FROM rooms r ORDER BY r.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rooms := []Room{}
	for rows.Next() {
		var r Room
		if err := rows.Scan(&r.ID, &r.Name, &r.LastMessageID); err != nil {
			return nil, err
		}
		rooms = append(rooms, r)
	}
	return rooms, rows.Err()
}

func (s *Store) RoomName(id int64) (string, bool) {
	var name string
	err := s.db.QueryRow(`SELECT name FROM rooms WHERE id = ?`, id).Scan(&name)
	return name, err == nil
}

func (s *Store) RoomExists(id int64) bool {
	var x int
	return s.db.QueryRow(`SELECT 1 FROM rooms WHERE id = ?`, id).Scan(&x) == nil
}

// ---- メッセージ ----

const msgCols = `m.id, m.room_id, m.user_id, u.display_name, m.body, m.file_store, m.file_name, m.file_type, m.file_size, m.created_at`

func scanMessage(sc interface{ Scan(...any) error }) (*Message, error) {
	var m Message
	var fname, ftype string
	var fsize int64
	if err := sc.Scan(&m.ID, &m.RoomID, &m.UserID, &m.UserName, &m.Body, &m.storedAs, &fname, &ftype, &fsize, &m.CreatedAt); err != nil {
		return nil, err
	}
	if m.storedAs != "" {
		m.File = &File{URL: "/files/" + m.storedAs, Name: fname, Type: ftype, Size: fsize}
	}
	return &m, nil
}

func (s *Store) AddMessage(roomID, userID int64, body string, f *File, storedAs string) (*Message, error) {
	var fname, ftype string
	var fsize int64
	if f != nil {
		fname, ftype, fsize = f.Name, f.Type, f.Size
	}
	res, err := s.db.Exec(`INSERT INTO messages(room_id, user_id, body, file_store, file_name, file_type, file_size, created_at)
		VALUES(?,?,?,?,?,?,?,?)`, roomID, userID, body, storedAs, fname, ftype, fsize, nowMs())
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.Message(id)
}

func (s *Store) Message(id int64) (*Message, error) {
	m, err := scanMessage(s.db.QueryRow(`SELECT `+msgCols+` FROM messages m JOIN users u ON u.id = m.user_id WHERE m.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return m, err
}

// Messages は before より古いメッセージを新しい順に最大 limit 件取り、古い順に並べて返す。
// before が 0 なら最新から。
func (s *Store) Messages(roomID, before int64, limit int) ([]*Message, error) {
	if before <= 0 {
		before = 1<<62 - 1
	}
	rows, err := s.db.Query(`SELECT `+msgCols+` FROM messages m JOIN users u ON u.id = m.user_id
		WHERE m.room_id = ? AND m.id < ? ORDER BY m.id DESC LIMIT ?`, roomID, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	msgs := []*Message{}
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, rows.Err()
}

func (s *Store) DeleteMessage(id int64) error {
	_, err := s.db.Exec(`DELETE FROM messages WHERE id = ?`, id)
	return err
}

func (s *Store) FileAccessible(storedAs string) (name, ctype string, ok bool) {
	err := s.db.QueryRow(`SELECT file_name, file_type FROM messages WHERE file_store = ?`, storedAs).Scan(&name, &ctype)
	return name, ctype, err == nil
}

// Backup はDBの一貫したコピーを dest に書き出す。
func (s *Store) Backup(dest string) error {
	_, err := s.db.Exec(`VACUUM INTO ?`, dest)
	return err
}
