#!/bin/sh
# 毎日のバックアップ用スクリプト。/etc/cron.daily/chat-backup として配置する。
# DB と添付ファイルを /var/backups/chat に保存し、14日より古いものを削除する。
set -eu
DEST=/var/backups/chat
STAMP=$(date +%Y%m%d)
mkdir -p "$DEST"
chown chat:chat "$DEST"
chmod 750 "$DEST"
rm -f "$DEST/chat-$STAMP.db"
sudo -u chat CHAT_DATA=/var/lib/chat /opt/chat/chat backup "$DEST/chat-$STAMP.db" >/dev/null
tar -C /var/lib/chat -czf "$DEST/uploads-$STAMP.tar.gz" uploads
find "$DEST" -type f -mtime +14 -delete
