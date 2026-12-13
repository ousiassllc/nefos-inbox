package update

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// zipEntry は makeZip の 1 エントリ。
type zipEntry struct {
	name string
	body string
	mode fs.FileMode // 0 なら 0644 の通常ファイル
}

func makeZip(t *testing.T, entries ...zipEntry) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "update.zip")
	f, err := os.Create(path) //nolint:gosec // テストの一時ディレクトリ
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		mode := e.mode
		if mode == 0 {
			mode = 0o644
		}
		h.SetMode(mode)
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtractZipKeepsContentAndExecutableBit(t *testing.T) {
	z := makeZip(t,
		zipEntry{name: "Nefos Inbox.app/", mode: fs.ModeDir | 0o755},
		zipEntry{name: "Nefos Inbox.app/Contents/MacOS/nefos-inbox", body: "bin", mode: 0o755},
		zipEntry{name: "Nefos Inbox.app/Contents/Info.plist", body: "plist"},
		zipEntry{name: "Nefos Inbox.app/Contents/Frameworks/lib", body: "libs/real", mode: fs.ModeSymlink | 0o777},
	)
	dest := filepath.Join(t.TempDir(), "out")
	if err := ExtractZip(z, dest, 1<<20); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dest, "Nefos Inbox.app/Contents/MacOS/nefos-inbox")
	b, err := os.ReadFile(bin) //nolint:gosec // テストの一時ディレクトリ
	if err != nil || string(b) != "bin" {
		t.Fatalf("bin = %q %v", b, err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(bin); fi.Mode().Perm()&0o100 == 0 {
			t.Errorf("実行権限が落ちた: %v", fi.Mode())
		}
	}
	if got, err := os.Readlink(filepath.Join(dest, "Nefos Inbox.app/Contents/Frameworks/lib")); err != nil || got != "libs/real" {
		t.Errorf("symlink = %q %v", got, err)
	}
}

// パスの安全性（zip slip）と、リンクの宛先、大きさの上限、同じ名前の 2 回目。
func TestExtractZipRejectsUnsafeEntries(t *testing.T) {
	cases := map[string][]zipEntry{
		"親へ出る":         {{name: "../evil", body: "x"}},
		"途中で親へ出る":      {{name: "a/../../evil", body: "x"}},
		"絶対パス":         {{name: "/etc/evil", body: "x"}},
		"リンクが展開先の外を指す": {{name: "App.app/l", body: "../../outside", mode: fs.ModeSymlink | 0o777}},
		"リンクが絶対パスを指す":  {{name: "App.app/l", body: "/etc", mode: fs.ModeSymlink | 0o777}},
		"深いリンクが外へ出る":   {{name: "App.app/a/b/l", body: "../../../../x", mode: fs.ModeSymlink | 0o777}},
		"同じ名前が 2 回":    {{name: "App.app/f", body: "1"}, {name: "App.app/f", body: "2"}},
		"リンクの連鎖で展開先の外へ出る": {
			{name: "App.app/l1", body: "..", mode: fs.ModeSymlink | 0o777},
			{name: "App.app/l1/b/e", body: "../../..", mode: fs.ModeSymlink | 0o777},
		},
		"リンクの宛先の途中の ..":     {{name: "App.app/a/l", body: "x/../../..", mode: fs.ModeSymlink | 0o777}},
		"通常でないエントリ（デバイスなど）": {{name: "App.app/dev", mode: fs.ModeDevice | 0o644}},
	}
	for name, entries := range cases {
		t.Run(name, func(t *testing.T) {
			parent := t.TempDir()
			dest := filepath.Join(parent, "out")
			if err := ExtractZip(makeZip(t, entries...), dest, 1<<20); err == nil {
				t.Fatal("受け付けた")
			}
			if _, err := os.Stat(filepath.Join(parent, "evil")); err == nil {
				t.Error("展開先の外に書いた")
			}
		})
	}
	t.Run("合計の大きさの上限", func(t *testing.T) {
		z := makeZip(t, zipEntry{name: "a", body: strings.Repeat("x", 100)}, zipEntry{name: "b", body: strings.Repeat("x", 100)})
		if err := ExtractZip(z, filepath.Join(t.TempDir(), "out"), 150); err == nil {
			t.Fatal("上限を超えたのに受け付けた")
		}
	})
}

// リンクは通常のファイルを書いたあとに作るので、リンクを通してファイルを書けない。
func TestExtractZipDoesNotWriteThroughSymlink(t *testing.T) {
	z := makeZip(t,
		zipEntry{name: "App.app/link", body: "real", mode: fs.ModeSymlink | 0o777},
		zipEntry{name: "App.app/real/f", body: "x"},
	)
	dest := filepath.Join(t.TempDir(), "out")
	if err := ExtractZip(z, dest, 1<<20); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "App.app/real/f")) //nolint:gosec // テストの一時ディレクトリ
	if err != nil || string(b) != "x" {
		t.Errorf("f = %q %v", b, err)
	}
}
