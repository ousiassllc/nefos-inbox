//go:build !windows

package update

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundleOf(t *testing.T) {
	got, err := BundleOf("/Applications/Nefos Inbox.app/Contents/MacOS/nefos-inbox")
	if err != nil || got != "/Applications/Nefos Inbox.app" {
		t.Errorf("got %q %v", got, err)
	}
	for _, bad := range []string{"/usr/local/bin/nefos-inbox", "/tmp/dev/nefos-inbox", "/Applications/Foo.app/Contents/Resources/nefos-inbox"} {
		if _, err := BundleOf(bad); err == nil {
			t.Errorf("%q を受け付けた", bad)
		}
	}
}

func TestFindApp(t *testing.T) {
	dir := t.TempDir()
	if _, err := FindApp(dir); err == nil {
		t.Error("空なのに見つかった")
	}
	_ = os.MkdirAll(filepath.Join(dir, "Nefos Inbox.app"), 0o700)
	_ = os.WriteFile(filepath.Join(dir, "README"), nil, 0o600)
	if got, err := FindApp(dir); err != nil || filepath.Base(got) != "Nefos Inbox.app" {
		t.Errorf("got %q %v", got, err)
	}
	_ = os.MkdirAll(filepath.Join(dir, "Other.app"), 0o700)
	if _, err := FindApp(dir); err == nil {
		t.Error(".app が 2 つあるのに受け付けた")
	}
}

// copyDir は SwapApp のテスト用のコピー（本物は ditto）。
func copyDir(_ context.Context, src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		b, err := os.ReadFile(p) //nolint:gosec // テストの一時ディレクトリ
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o600) //nolint:gosec // テストの一時ディレクトリ
	})
}

func writeApp(t *testing.T, root, name, version string) string {
	t.Helper()
	app := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(app, "Contents"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "version"), []byte(version), 0o600); err != nil {
		t.Fatal(err)
	}
	return app
}

func readVersion(t *testing.T, app string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(app, "Contents", "version")) //nolint:gosec // テストの一時ディレクトリ
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSwapAppReplacesAndCleansUp(t *testing.T) {
	apps := t.TempDir()
	cur := writeApp(t, apps, "Nefos Inbox.app", "old")
	n := writeApp(t, t.TempDir(), "Nefos Inbox.app", "new")
	if err := SwapApp(t.Context(), cur, n, copyDir); err != nil {
		t.Fatal(err)
	}
	if got := readVersion(t, cur); got != "new" {
		t.Errorf("version = %q", got)
	}
	entries, _ := os.ReadDir(apps)
	if len(entries) != 1 {
		t.Errorf("作業用のファイルが残っている: %v", entries)
	}
}

// 写しの失敗では今の版に触らない。入れ替えの途中の失敗は今の版に戻す。
func TestSwapAppKeepsCurrentOnFailure(t *testing.T) {
	apps := t.TempDir()
	cur := writeApp(t, apps, "Nefos Inbox.app", "old")
	n := writeApp(t, t.TempDir(), "Nefos Inbox.app", "new")

	failCopy := func(context.Context, string, string) error { return errors.New("disk full") }
	if err := SwapApp(t.Context(), cur, n, failCopy); err == nil || readVersion(t, cur) != "old" {
		t.Fatalf("写しの失敗: err=%v", err)
	}

	// 写しは成功するが、所定の名前に動かせない（写しが消えている）→ 今の版に戻る
	vanish := func(ctx context.Context, src, dst string) error {
		if err := copyDir(ctx, src, dst); err != nil {
			return err
		}
		return os.RemoveAll(dst)
	}
	if err := SwapApp(t.Context(), cur, n, vanish); err == nil || readVersion(t, cur) != "old" {
		t.Fatalf("入れ替えの失敗: err=%v", err)
	}
	if entries, _ := os.ReadDir(apps); len(entries) != 1 {
		t.Errorf("残りがある: %v", entries)
	}
}

func TestRelaunchCommandWaitsForPidThenOpens(t *testing.T) {
	name, args := RelaunchCommand(4242, "/Applications/Nefos Inbox.app")
	if name != "/bin/sh" || len(args) != 5 || args[0] != "-c" || args[3] != "4242" || args[4] != "/Applications/Nefos Inbox.app" {
		t.Fatalf("%s %q", name, args)
	}
	// アプリのパスはシェルの文字列に埋め込まず、引数として渡す（空白・引用符で壊れない）
	if strings.Contains(args[1], "Applications") || !strings.Contains(args[1], `open -n "$2"`) || !strings.Contains(args[1], `kill -0 "$1"`) {
		t.Errorf("script = %q", args[1])
	}
}

// 原子的な入れ替え（macOS の RENAME_SWAP）が使える環境では、今の .app を脇へ寄せる中間の状態を作らず、入れ替え後に古い版を消す。
func TestSwapAppUsesAtomicExchangeWhenAvailable(t *testing.T) {
	apps := t.TempDir()
	cur := writeApp(t, apps, "Nefos Inbox.app", "old")
	n := writeApp(t, t.TempDir(), "Nefos Inbox.app", "new")
	var gone bool
	orig := exchange
	exchange = func(a, b string) error {
		// 取り替えの瞬間も、b（今の .app）はいつもそこにある
		tmp := a + ".tmp"
		for _, mv := range [][2]string{{a, tmp}, {b, a}, {tmp, b}} {
			if err := os.Rename(mv[0], mv[1]); err != nil {
				return err
			}
		}
		_, err := os.Stat(b)
		gone = err != nil
		return nil
	}
	defer func() { exchange = orig }()
	if err := SwapApp(t.Context(), cur, n, copyDir); err != nil {
		t.Fatal(err)
	}
	if got := readVersion(t, cur); got != "new" || gone {
		t.Errorf("version=%q gone=%v", got, gone)
	}
	if entries, _ := os.ReadDir(apps); len(entries) != 1 {
		t.Errorf("古い版・作業用のものが残っている: %v", entries)
	}
}
