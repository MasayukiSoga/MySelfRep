# 少人数グループ向けチャット

さくらのVPS 最小構成(メモリ512MB〜1GB)の Linux で動かすことを想定した、軽量なセルフホスト型チャットです。
クライアントは **Android のスマホアプリ(PWA)** として使います。Play ストアを通さず、Chrome から「インストール」するだけでホーム画面にアイコンが追加され、アプリを閉じていても新着メッセージが通知されます。

- **単一バイナリ**(Go製・約11MB)。画面(HTML/JS/CSS)もバイナリに内蔵
- **SQLite** に保存するので DB サーバー不要
- メモリ使用量は **十数MB** 程度
- アプリはサーバーから直接インストール(ストア登録・開発者登録・Firebase などの外部サービス不要)

## 機能

- Android アプリとしてインストール(全画面表示・ホーム画面アイコン・オフラインでも起動)
- **プッシュ通知**: アプリを閉じていても届く。同じルームの通知は1つにまとめて表示。アプリを開いている間は通知しない
- 招待制のアカウント登録(管理者が招待リンクを発行 → 本人がユーザー名・パスワードを設定)
- 複数ルーム(誰でも作成可)
- WebSocket によるリアルタイム配信、オンライン表示
- 過去ログの保存・スクロールで遡り
- 画像・ファイル添付(クリップボード貼り付け、ドラッグ&ドロップ対応。画像はインライン表示)
- 未読表示(ルームごとのバッジ、メニューボタンの赤丸)
- 自分の投稿の削除(スマホでは長押し。管理者は全投稿を削除可)
- 表示名・パスワードの変更
- 日本語入力対応(変換確定の Enter では送信しない)
- Android の戻るボタン対応、ダークモード対応
- PC のブラウザからも同じ URL で利用可能

## 仕組み

```
ブラウザ ──HTTPS/WSS──> Caddy(:443, 証明書自動取得) ──> chat(127.0.0.1:8080) ──> SQLite (/var/lib/chat)
```

| ファイル | 役割 |
|---|---|
| `main.go` | 起動処理と管理コマンド(ユーザー作成・招待発行・バックアップ等) |
| `server.go` | HTTP API、認証、ファイル添付、CSRF/レート制限 |
| `hub.go` | WebSocket 接続の管理と全員へのイベント配信、アプリ表示中かどうかの把握 |
| `push.go` | プッシュ通知(Web Push / VAPID)の送信 |
| `store.go` | SQLite へのデータ保存 |
| `web/` | アプリ画面(素の HTML/CSS/JS。ビルド不要)、`sw.js`(通知受信・オフライン起動)、`manifest.webmanifest`(アプリ名・アイコン) |
| `deploy/` | systemd・Caddy・バックアップの設定例 |

## 手元で動かす

Go 1.24 以上が必要です(必要なバージョンの Go は自動でダウンロードされます)。

```sh
make build
./bin/chat useradd -admin -display 管理者 admin   # パスワードを聞かれる
make run                                            # http://127.0.0.1:8080 を開く
```

テスト: `make test`

アプリ名を変えたい場合は `web/manifest.webmanifest` の `name` / `short_name` を書き換えてからビルドします。

> インストールとプッシュ通知は **HTTPS が必須** です(手元の `127.0.0.1` は例外的に動作します)。本番では下記の Caddy で HTTPS 化してください。

---

## さくらのVPS へのデプロイ

以下は **Ubuntu 24.04** を選んだ場合の手順です。

### 0. 事前準備

1. **ドメイン**: HTTPS 化のためにドメイン(サブドメインで可)が必要です。DNS で `chat.example.com` の A レコードを VPS の IP アドレスに向けます。
2. **パケットフィルター**: さくらのVPS コントロールパネルの「パケットフィルター」で **SSH(22)** と **Web(80/443)** を許可します。
3. **スワップ**(512MB プランの場合推奨。チャット自体は軽量ですが、OS 更新時などの保険として):
   ```sh
   sudo fallocate -l 1G /swapfile && sudo chmod 600 /swapfile
   sudo mkswap /swapfile && sudo swapon /swapfile
   echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
   ```

### 1. ビルドして転送(手元のPCで)

```sh
make linux
scp bin/chat-linux-amd64 deploy/chat.service deploy/Caddyfile deploy/backup.sh ubuntu@VPSのIP:~
```

### 2. サーバーに配置(VPS上で)

```sh
# 専用ユーザーとバイナリ
sudo useradd --system --no-create-home --shell /usr/sbin/nologin chat
sudo install -d /opt/chat
sudo install -m 755 ~/chat-linux-amd64 /opt/chat/chat

# systemd に登録して起動
sudo install -m 644 ~/chat.service /etc/systemd/system/chat.service
sudo systemctl daemon-reload
sudo systemctl enable --now chat
systemctl status chat
```

### 3. Caddy(HTTPS リバースプロキシ)

```sh
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install -y caddy

# chat.example.com を自分のドメインに書き換えてから配置
sudo install -m 644 ~/Caddyfile /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

ufw を有効にしている場合は `sudo ufw allow 80,443/tcp` も実行してください。

### 4. 最初の管理者を作成

```sh
sudo -u chat CHAT_DATA=/var/lib/chat /opt/chat/chat useradd -admin -display 管理者 admin
```

`https://chat.example.com` を開いてログインできれば完了です。

### 5. メンバーを招待

ログイン後、☰ → ⚙(設定) → **「招待リンクを発行」** を押すと Android の共有画面が開くので、LINE やメールで相手に送ります(7日間有効・1回限り)。

### 6. メンバーのスマホでの使い始め方(Android)

1. 届いた招待リンクを **Chrome** で開く
2. ユーザー名・表示名・パスワードを入力して「登録」
3. 画面上部の **「インストール」** を押す(表示されない場合は Chrome のメニュー ⋮ →「ホーム画面に追加」→「インストール」)
4. ホーム画面のアイコンからアプリを起動し、**「通知をオン」** →「許可」

これで以降はアプリを閉じていても通知が届きます。

> **通知が届かない・遅れる場合**: Android の「設定 → アプリ → チャット(または Chrome) → バッテリー」を **「制限なし」** にしてください。機種によっては省電力機能が通知を止めることがあります。

コマンドでも発行できます:
```sh
sudo -u chat CHAT_DATA=/var/lib/chat /opt/chat/chat invite
```

### 7. バックアップ(推奨)

```sh
sudo install -m 755 ~/backup.sh /etc/cron.daily/chat-backup
```

毎日 `/var/backups/chat` に DB と添付ファイルを保存し、14日分を残します。VPS が壊れたときに備え、ときどき手元にもコピーしておくと安心です。

### 更新するとき

```sh
make linux && scp bin/chat-linux-amd64 ubuntu@VPSのIP:~
# VPS上で
sudo install -m 755 ~/chat-linux-amd64 /opt/chat/chat && sudo systemctl restart chat
```

接続中のブラウザは自動で再接続します。

## 管理コマンド

すべて `sudo -u chat CHAT_DATA=/var/lib/chat /opt/chat/chat <コマンド>` の形で実行します。

| コマンド | 内容 |
|---|---|
| `users` | ユーザー一覧 |
| `useradd [-admin] [-display 表示名] NAME` | ユーザー作成 |
| `passwd NAME` | パスワード再設定(パスワードを忘れた人向け) |
| `userdel NAME` | ユーザーとその投稿を削除(反映には `systemctl restart chat`) |
| `invite [-days 7]` | 招待コード発行 |
| `backup DEST.db` | DB のバックアップ |

ログ: `journalctl -u chat -f`

## セキュリティについて

- パスワードは bcrypt でハッシュ化。ログイン・登録の失敗は IP ごとに 15分10回まで
- セッションは HttpOnly / SameSite=Lax / Secure(HTTPS時) の Cookie。90日間有効(使うたびに延長)
- 状態を変更するリクエストと WebSocket は Origin を検査(CSRF対策)
- 添付ファイルはログインユーザーのみ取得可。画像以外は必ずダウンロード扱いで配信
- アプリは 127.0.0.1 のみで待ち受け、外部公開は Caddy 経由の HTTPS のみ
- プッシュ通知の中身は端末の鍵で暗号化されて送られるため、中継する Google のサーバーは内容を読めません。通知はログアウトすると届かなくなります
- メッセージはサーバー上に平文で保存されます(エンドツーエンド暗号化ではありません)
