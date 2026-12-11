package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

const usage = `少人数グループ向けチャットサーバー

使い方:
  chat serve    [-addr 127.0.0.1:8080] [-data DIR] [-max-upload-mb 10] [-trust-proxy] [-push-contact mailto:you@example.com]
  chat useradd  [-data DIR] [-admin] [-display 表示名] NAME   ユーザーを作成(パスワードは対話入力)
  chat passwd   [-data DIR] NAME                             パスワードを変更
  chat userdel  [-data DIR] NAME                             ユーザーと投稿を削除
  chat users    [-data DIR]                                  ユーザー一覧
  chat invite   [-data DIR] [-days 7]                        招待コードを発行
  chat backup   [-data DIR] DEST.db                          DBのバックアップを作成

-data の既定値は環境変数 CHAT_DATA、未設定なら ./data
`

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "serve":
		err = cmdServe(args)
	case "useradd":
		err = cmdUserAdd(args)
	case "passwd":
		err = cmdPasswd(args)
	case "userdel":
		err = cmdUserDel(args)
	case "users":
		err = cmdUsers(args)
	case "invite":
		err = cmdInvite(args)
	case "backup":
		err = cmdBackup(args)
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "不明なコマンド: %s\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

func defaultDataDir() string {
	if d := os.Getenv("CHAT_DATA"); d != "" {
		return d
	}
	return "./data"
}

func newFlagSet(name string) (*flag.FlagSet, *string) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	data := fs.String("data", defaultDataDir(), "データディレクトリ")
	return fs, data
}

// openData はデータディレクトリを用意してDBを開く。
func openData(dir string) (*Store, string, error) {
	uploads := filepath.Join(dir, "uploads")
	if err := os.MkdirAll(uploads, 0o750); err != nil {
		return nil, "", err
	}
	st, err := OpenStore(filepath.Join(dir, "chat.db"))
	return st, uploads, err
}

func cmdServe(args []string) error {
	fs, data := newFlagSet("serve")
	addr := fs.String("addr", "127.0.0.1:8080", "待ち受けアドレス")
	maxMB := fs.Int64("max-upload-mb", 10, "添付ファイルの最大サイズ(MB)")
	trustProxy := fs.Bool("trust-proxy", false, "リバースプロキシの X-Forwarded-For / X-Forwarded-Proto を信用する")
	pushSubject := fs.String("push-contact", "mailto:admin@example.com", "プッシュ通知サービスに伝える連絡先(mailto: または https: のURL)")
	fs.Parse(args)

	st, uploads, err := openData(*data)
	if err != nil {
		return err
	}
	defer st.Close()

	srv, err := NewServer(st, uploads, *maxMB<<20, *trustProxy, *pushSubject)
	if err != nil {
		return err
	}
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				st.PurgeExpired()
			}
		}
	}()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on http://%s (data: %s)", *addr, *data)
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	log.Print("shutting down...")
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	httpSrv.Shutdown(sctx)
	return nil
}

func readPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func askNewPassword() (string, error) {
	p1, err := readPassword("パスワード: ")
	if err != nil {
		return "", err
	}
	if len(p1) < minPasswordLen {
		return "", fmt.Errorf("パスワードは%d文字以上にしてください", minPasswordLen)
	}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		p2, err := readPassword("もう一度: ")
		if err != nil {
			return "", err
		}
		if p1 != p2 {
			return "", errors.New("パスワードが一致しません")
		}
	}
	return p1, nil
}

func oneName(fs *flag.FlagSet) (string, error) {
	if fs.NArg() != 1 {
		return "", errors.New("ユーザー名を1つ指定してください")
	}
	return fs.Arg(0), nil
}

func cmdUserAdd(args []string) error {
	fs, data := newFlagSet("useradd")
	admin := fs.Bool("admin", false, "管理者にする")
	display := fs.String("display", "", "表示名(省略時はユーザー名)")
	fs.Parse(args)
	name, err := oneName(fs)
	if err != nil {
		return err
	}
	if !loginNameRe.MatchString(name) {
		return errors.New("ユーザー名は半角英数字と _ . - で2〜32文字にしてください")
	}
	dn := strings.TrimSpace(*display)
	if dn == "" {
		dn = name
	}
	if !validDisplayName(dn) {
		return errors.New("表示名は1〜32文字にしてください")
	}
	st, _, err := openData(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	pw, err := askNewPassword()
	if err != nil {
		return err
	}
	u, err := st.CreateUser(name, dn, pw, *admin)
	if err != nil {
		return err
	}
	role := "一般"
	if u.IsAdmin {
		role = "管理者"
	}
	fmt.Printf("ユーザー %q を作成しました (id=%d, %s)\n", u.Name, u.ID, role)
	return nil
}

func cmdPasswd(args []string) error {
	fs, data := newFlagSet("passwd")
	fs.Parse(args)
	name, err := oneName(fs)
	if err != nil {
		return err
	}
	st, _, err := openData(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	u, err := st.UserByName(name)
	if err != nil {
		return fmt.Errorf("ユーザー %q: %w", name, err)
	}
	pw, err := askNewPassword()
	if err != nil {
		return err
	}
	if err := st.SetPassword(u.ID, pw); err != nil {
		return err
	}
	fmt.Println("パスワードを変更しました(既存のログインはすべて無効になりました)")
	return nil
}

func cmdUserDel(args []string) error {
	fs, data := newFlagSet("userdel")
	fs.Parse(args)
	name, err := oneName(fs)
	if err != nil {
		return err
	}
	st, uploads, err := openData(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	u, err := st.UserByName(name)
	if err != nil {
		return fmt.Errorf("ユーザー %q: %w", name, err)
	}
	files, err := st.DeleteUser(u.ID)
	if err != nil {
		return err
	}
	for _, f := range files {
		os.Remove(filepath.Join(uploads, f))
	}
	fmt.Printf("ユーザー %q と投稿を削除しました\n", name)
	fmt.Println("※ 接続中の場合はサーバー再起動で切断されます")
	return nil
}

func cmdUsers(args []string) error {
	fs, data := newFlagSet("users")
	fs.Parse(args)
	st, _, err := openData(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	users, err := st.Users()
	if err != nil {
		return err
	}
	for _, u := range users {
		mark := ""
		if u.IsAdmin {
			mark = " [管理者]"
		}
		fmt.Printf("%4d  %-20s %s%s\n", u.ID, u.Name, u.DisplayName, mark)
	}
	return nil
}

func cmdInvite(args []string) error {
	fs, data := newFlagSet("invite")
	days := fs.Int("days", 7, "有効日数")
	fs.Parse(args)
	st, _, err := openData(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	code, err := st.CreateInvite(time.Duration(*days) * 24 * time.Hour)
	if err != nil {
		return err
	}
	fmt.Printf("招待コード: %s  (%d日間有効・1回限り)\n", code, *days)
	fmt.Println("登録URL例: https://あなたのドメイン/#invite=" + code)
	return nil
}

func cmdBackup(args []string) error {
	fs, data := newFlagSet("backup")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("出力先ファイルを指定してください")
	}
	dest := fs.Arg(0)
	if _, err := os.Stat(dest); err == nil {
		return fmt.Errorf("%s は既に存在します", dest)
	}
	st, _, err := openData(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Backup(dest); err != nil {
		return err
	}
	fmt.Printf("バックアップを作成しました: %s\n(添付ファイルは %s を別途コピーしてください)\n", dest, filepath.Join(*data, "uploads"))
	return nil
}
