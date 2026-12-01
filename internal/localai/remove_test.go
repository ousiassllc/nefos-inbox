package localai

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func testLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, nil)), &buf
}

func TestRemoveAllRetryRemoves(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "runtime")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	log, buf := testLogger()
	if err := removeAllRetry(context.Background(), log, dir, 3, time.Millisecond, func(error) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("消えていません: %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("成功したのにログが出ました: %s", buf)
	}
}

// 消せない path（親が読み取り専用）を作る。Windows の ERROR_ACCESS_DENIED の代わりに、Linux では EACCES で試す。
func lockedDir(t *testing.T) string {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root は権限の検査を通り抜けるため、消せない状況を作れない")
	}
	dir := filepath.Join(t.TempDir(), "runtime")
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sub, 0o500); err != nil { //nolint:gosec // 消せない状況を作るテスト用
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(sub, 0o700) }) //nolint:gosec // 後始末の権限戻し
	return dir
}

func TestRemoveAllRetryStopsAtLimitAndLogsEachFailure(t *testing.T) {
	dir := lockedDir(t)
	log, buf := testLogger()
	calls := 0
	err := removeAllRetry(context.Background(), log, dir, 3, time.Millisecond, func(error) bool { calls++; return true })
	if !errors.Is(err, syscall.EACCES) {
		t.Fatalf("err = %v, want EACCES を辿れる error", err)
	}
	if !strings.Contains(err.Error(), "errno=13") {
		t.Fatalf("err に errno がありません: %v", err)
	}
	if calls != 2 { // 3 回試して、再試行するかの判断は最後の 1 回の前までの 2 回
		t.Fatalf("retryable の判定が %d 回（2 回のはず）", calls)
	}
	if n := strings.Count(buf.String(), "level=WARN"); n != 2 {
		t.Fatalf("途中の失敗のログが %d 回（2 回のはず）:\n%s", n, buf)
	}
	if !strings.Contains(buf.String(), "errno=13") {
		t.Fatalf("ログに errno がありません:\n%s", buf)
	}
}

func TestRemoveAllRetryDoesNotRetryOtherErrors(t *testing.T) {
	dir := lockedDir(t)
	log, buf := testLogger()
	calls := 0
	err := removeAllRetry(context.Background(), log, dir, 5, time.Millisecond, func(error) bool { calls++; return false })
	if err == nil || calls != 1 {
		t.Fatalf("err = %v, retryable 判定 %d 回（即失敗の 1 回のはず）", err, calls)
	}
	if buf.Len() != 0 {
		t.Fatalf("再試行しないのに途中のログが出ました:\n%s", buf)
	}
}

func TestRemoveAllRetrySucceedsAfterTransientFailure(t *testing.T) {
	dir := lockedDir(t)
	sub := filepath.Join(dir, "sub")
	log, _ := testLogger()
	calls := 0
	err := removeAllRetry(context.Background(), log, dir, 5, time.Millisecond, func(error) bool {
		calls++
		if calls == 2 {
			_ = os.Chmod(sub, 0o700) //nolint:gosec // 2 回目の失敗のあと、ほかのプロセスが閉じたつもり
		}
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("retryable の判定が %d 回（2 回のはず）", calls)
	}
}

func TestRemoveAllRetryStopsWhenContextEnds(t *testing.T) {
	dir := lockedDir(t)
	log, _ := testLogger()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		// 間隔が 1 時間でも、ctx が終われば待たずに戻る。
		done <- removeAllRetry(ctx, log, dir, 100, time.Hour, func(error) bool { cancel(); return true })
	}()
	select {
	case err := <-done:
		if !errors.Is(err, syscall.EACCES) {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ctx が終わっても戻りません")
	}
}
