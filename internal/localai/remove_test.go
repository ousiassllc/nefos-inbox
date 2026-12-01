package localai

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// errAccessDenied は Windows の ERROR_ACCESS_DENIED（5）の代わりの、どの OS でも作れる errno つきの error。
var errAccessDenied = &fs.PathError{Op: "unlinkat", Path: "runtime", Err: syscall.Errno(5)}

func testLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, nil)), &buf
}

// failNTimes は最初の n 回だけ errAccessDenied を返す remove の代役と、呼ばれた回数。
func failNTimes(n int) (func(string) error, *int) {
	calls := 0
	return func(string) error {
		calls++
		if calls <= n {
			return errAccessDenied
		}
		return nil
	}, &calls
}

func always(error) bool { return true }

func TestRemoveAllRetrySucceedsAfterTransientFailure(t *testing.T) {
	rm, calls := failNTimes(2)
	log, buf := testLogger()
	if err := removeAllRetry(context.Background(), log, rm, "x", 5, time.Millisecond, always); err != nil {
		t.Fatal(err)
	}
	if *calls != 3 {
		t.Fatalf("remove が %d 回（3 回のはず）", *calls)
	}
	// 途中で消せなかった 2 回は、成功しても errno つきでログに残る。
	if n := strings.Count(buf.String(), "level=WARN"); n != 2 || !strings.Contains(buf.String(), "errno=5") {
		t.Fatalf("途中の失敗のログが足りません:\n%s", buf)
	}
}

func TestRemoveAllRetryNoLogOnFirstSuccess(t *testing.T) {
	rm, calls := failNTimes(0)
	log, buf := testLogger()
	if err := removeAllRetry(context.Background(), log, rm, "x", 5, time.Millisecond, always); err != nil {
		t.Fatal(err)
	}
	if *calls != 1 || buf.Len() != 0 {
		t.Fatalf("calls = %d, log = %q", *calls, buf)
	}
}

func TestRemoveAllRetryStopsAtLimit(t *testing.T) {
	rm, calls := failNTimes(100)
	log, buf := testLogger()
	err := removeAllRetry(context.Background(), log, rm, "x", 3, time.Millisecond, always)
	if !errors.Is(err, syscall.Errno(5)) || !strings.Contains(err.Error(), "errno=5") {
		t.Fatalf("err = %v, want errno=5 を辿れて文字列にも出る error", err)
	}
	if *calls != 3 {
		t.Fatalf("remove が %d 回（上限の 3 回のはず）", *calls)
	}
	if n := strings.Count(buf.String(), "level=WARN"); n != 2 { // 最後の失敗は戻り値で返す（呼び出し側がログに残す）
		t.Fatalf("途中の失敗のログが %d 回（2 回のはず）:\n%s", n, buf)
	}
}

func TestRemoveAllRetryDoesNotRetryOtherErrors(t *testing.T) {
	rm, calls := failNTimes(100)
	log, buf := testLogger()
	err := removeAllRetry(context.Background(), log, rm, "x", 5, time.Millisecond, func(error) bool { return false })
	if err == nil || *calls != 1 {
		t.Fatalf("err = %v, remove %d 回（即失敗の 1 回のはず）", err, *calls)
	}
	if buf.Len() != 0 {
		t.Fatalf("再試行しないのに途中のログが出ました:\n%s", buf)
	}
}

// signalHandler は最初のログが出たら notify を閉じる（再試行の待ちに入ったことを知らせる）。
type signalHandler struct {
	slog.Handler
	once   sync.Once
	notify chan struct{}
}

func (h *signalHandler) Handle(ctx context.Context, r slog.Record) error {
	h.once.Do(func() { close(h.notify) })
	return h.Handler.Handle(ctx, r)
}

func TestRemoveAllRetryStopsWhenContextEnds(t *testing.T) {
	h := &signalHandler{Handler: slog.NewTextHandler(io.Discard, nil), notify: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rm, calls := failNTimes(100)
	done := make(chan error, 1)
	go func() {
		// 間隔が 1 時間でも、1 回目の失敗のあとに ctx が終われば待たずに戻る。
		done <- removeAllRetry(ctx, slog.New(h), rm, "x", 100, time.Hour, always)
	}()
	select {
	case <-h.notify:
	case <-time.After(5 * time.Second):
		t.Fatal("1 回目の失敗のログが出ません")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, syscall.Errno(5)) || *calls != 1 {
			t.Fatalf("err = %v, remove %d 回", err, *calls)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ctx が終わっても戻りません")
	}
}

// ctx がすでに終わっていて再試行せずに戻るときも、消せなかった error はログに残る（呼び出し側は中止のログを出さない）。
func TestRemoveAllRetryLogsFailureWhenContextAlreadyEnded(t *testing.T) {
	log, buf := testLogger()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rm, calls := failNTimes(100)
	if err := removeAllRetry(ctx, log, rm, "x", 5, time.Millisecond, always); err == nil || *calls != 1 {
		t.Fatalf("err = %v, remove %d 回", err, *calls)
	}
	if !strings.Contains(buf.String(), "errno=5") {
		t.Fatalf("消せなかった error がログにありません:\n%s", buf)
	}
}
