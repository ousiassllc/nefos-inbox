package localai

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"syscall"
	"time"
)

const (
	// removeAttempts は古い runtime/ の削除を試す回数の上限（最初の 1 回を含む）。
	removeAttempts = 10
	// removeInterval は削除を試す間隔。ウイルス対策ソフトの検査や、止めたばかりの ollama.exe のハンドルが閉じるのを待つ。
	removeInterval = 500 * time.Millisecond
)

// removeAllRetry は remove(path)（本番は os.RemoveAll）を、retryable な error のときだけ interval 間隔で最大 attempts 回まで試す。
// 途中で消せなかった error は、再試行する前にその都度ログへ残す。ctx が終わったら待たずに打ち切り、そのときまでの error を返す。
// 返す error には errno が分かるように番号を添える（Windows の errno は Error() が文言だけで番号を出さないため）。
func removeAllRetry(ctx context.Context, log *slog.Logger, remove func(string) error, path string, attempts int, interval time.Duration, retryable func(error) bool) error {
	var err error
	for i := 1; ; i++ {
		if err = withErrno(remove(path)); err == nil {
			return nil
		}
		if i >= attempts || !retryable(err) {
			return err
		}
		log.Warn("古い Ollama を消せなかったので再試行します", "attempt", i, "max", attempts, "cause", err)
		if ctx.Err() != nil { // 中止のときは呼び出し側がログを出さないので、この失敗はここで残したものが最後になる
			return err
		}
		t := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			t.Stop()
			return err
		case <-t.C:
		}
	}
}

// withErrno は err の中に errno があれば、その番号を添えた error にする（errors.Is・As は元の error を辿れる）。
func withErrno(err error) error {
	var en syscall.Errno
	if err != nil && errors.As(err, &en) {
		return fmt.Errorf("%w (errno=%d)", err, uintptr(en))
	}
	return err
}
