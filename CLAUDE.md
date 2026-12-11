# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A self-hosted chat server for small groups, designed to run on a minimal Sakura VPS (512MB–1GB RAM, Linux). Single Go binary with an embedded vanilla-JS frontend and SQLite storage. The client is used as an installable **Android PWA** with Web Push notifications (no app store, no Firebase). User-facing docs (README) are in Japanese.

## Commands

- Build: `make build` (→ `bin/chat`)
- Linux deploy binary: `make linux` (→ `bin/chat-linux-amd64`, CGO disabled, static)
- Run locally: `make run` (serves on 127.0.0.1:8080, data in `./data`)
- Test all: `make test` / `go test ./...`
- Single test: `go test -run TestUpload ./...`
- Admin CLI: `./bin/chat useradd -admin NAME`, `invite`, `passwd`, `userdel`, `users`, `backup` (all take `-data DIR` or `CHAT_DATA`)

## Architecture

- Everything is `package main` at the repo root.
- `store.go`: SQLite via `modernc.org/sqlite` (pure Go, no CGO). One open connection (`SetMaxOpenConns(1)`), WAL mode. Schema is created idempotently at startup; a `general` room is seeded. Session tokens are stored as SHA-256 hashes.
- `server.go`: REST API on Go 1.22+ `ServeMux` method patterns. All writes (post message, delete, create room, etc.) go through REST; `auth()` wraps handlers and passes `*User`. `checkOrigin` middleware rejects cross-origin non-GET requests (CSRF), alongside SameSite=Lax cookies. Uploads are saved under `data/uploads/<random hex>`; only PNG/JPEG/GIF/WebP are served inline, everything else as `application/octet-stream` attachment.
- `hub.go`: WebSocket (`github.com/coder/websocket`) is used for server→client events (clients only send visibility state, see push.go). Every connected client receives every event (`message`, `deleted`, `room`, `user`, `presence`) — there is no per-room subscription, by design for small groups. Slow clients are dropped and reconnect.
- `push.go`: Web Push via `github.com/SherClockHolmes/webpush-go`. VAPID keys are generated on first start and kept in the `settings` table. `push_subscriptions` rows reference `sessions(token_hash)` with ON DELETE CASCADE, so logout/expiry/password change drops a device's subscription automatically. Pushes go through a single background queue and skip users who currently have the app in the foreground (`Hub.VisibleUsers`, fed by `{"type":"visibility"}` messages the client sends over the WS — the only client→server WS message). Endpoints must be https hostnames (SSRF guard; `Server.insecurePush` relaxes this in tests). `push_test.go` decrypts the RFC 8291 payload to verify content.
- `web/sw.js`: service worker — network-first shell cache (never caches `/api/`, `/files/`, `/ws`), `push` handler merges notifications per room via tag `room-<id>`, `notificationclick` posts `open-room` to an open window or opens `/#room=<id>`. Bump `CACHE` when changing the shell file list.
- `web/`: embedded with `//go:embed web`. No build step. CSP forbids inline scripts/styles, so keep JS/CSS in separate files. Unread state is tracked client-side in `localStorage` (`seen:<roomId>` = last seen message id), compared against `last_message_id` from `/api/rooms`.
- Headless Chromium always denies notification permission, so browser tests of the push UI must stub `registration.showNotification` inside the service worker.
- `deploy/`: systemd unit (runs as `chat` user, data in `/var/lib/chat`), Caddyfile (TLS + reverse proxy), daily backup script. The server must run with `-trust-proxy` behind Caddy so client IPs (rate limiting) and the Secure cookie flag work.
