package localaitests

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/ousiassllc/nefos-inbox/internal/localai"
)

// syncBuffer は slog の出力を並行に書いても安全に貯める。
type syncBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// 古い runtime/ を消せないとき、画面の理由は今のまま（パスを含まない）で、ログの cause に errno が残る。
// 再試行は Windows の ERROR_ACCESS_DENIED と ERROR_SHARING_VIOLATION だけなので、ここ（Windows 以外）ではすぐ失敗する。
func TestInstallRemoveFailureLogsErrno(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("読み取り専用ディレクトリで消せない状況を作る。Windows と root では作れない")
	}
	body := goodZip(t)
	u, hc := serveTLS(t, serveBody(body))
	dir := filepath.Join(t.TempDir(), "ollama")
	installFake(t, dir, "v0.0.1")
	locked := filepath.Join(dir, "runtime", "locked")
	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(locked, "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o500); err != nil { //nolint:gosec // 中のファイルを消せない状況を作るテスト用
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })                    //nolint:gosec // 後始末の権限戻し
	if f, err := os.Create(filepath.Join(locked, "probe")); err == nil { //nolint:gosec // テストの一時ディレクトリ内。権限を無視する環境（CAP_DAC_OVERRIDE など）では消せない状況を作れない
		_ = f.Close()
		t.Skip("読み取り専用にしても書き込めるため、消せない状況を作れない")
	}

	logs := &syncBuffer{}
	m, _ := newManager(t, localai.Options{
		Dir: dir, HTTPClient: hc, Pin: pinFor(body, u),
		Logger: slog.New(slog.NewTextHandler(logs, nil)),
	})
	if err := m.StartInstall(); err != nil {
		t.Fatal(err)
	}
	st := waitJobEnd(t, m)
	if st.Installed || st.LastError != "古い Ollama を消せませんでした。" {
		t.Fatalf("%+v", st)
	}
	if strings.Contains(st.LastError, string(filepath.Separator)) {
		t.Fatalf("LastError にパスが含まれています: %q", st.LastError)
	}
	out := logs.String()
	want := fmt.Sprintf("errno=%d", syscall.EACCES)
	if !strings.Contains(out, "reason=") || !strings.Contains(out, "cause=") || !strings.Contains(out, want) {
		t.Fatalf("ログに reason・cause・%s がありません:\n%s", want, out)
	}
	if n := strings.Count(out, "level=WARN"); n != 1 {
		t.Fatalf("再試行しない環境で Warn が %d 回出ました（1 回のはず）:\n%s", n, out)
	}
}
