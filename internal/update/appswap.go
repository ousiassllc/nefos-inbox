//go:build !windows

package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// BundleOf は実行ファイルのパス（…/Nefos Inbox.app/Contents/MacOS/nefos-inbox）から .app を求める。.app の中から動いていなければエラー（開発の実行など）。
func BundleOf(exe string) (string, error) {
	macos := filepath.Dir(exe)
	contents := filepath.Dir(macos)
	app := filepath.Dir(contents)
	if filepath.Base(macos) != "MacOS" || filepath.Base(contents) != "Contents" || !strings.HasSuffix(app, ".app") {
		return "", errors.New("not running from an app bundle")
	}
	return app, nil
}

// FindApp は dir の直下にある .app をただ 1 つ返す（更新の zip は .app を 1 つだけ固めたもの）。
func FindApp(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read extracted dir: %w", err)
	}
	var apps []string
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".app") {
			apps = append(apps, filepath.Join(dir, e.Name()))
		}
	}
	if len(apps) != 1 {
		return "", fmt.Errorf("expected exactly one .app in the update, found %d", len(apps))
	}
	return apps[0], nil
}

// CopyTree は src のディレクトリを dst にコピーする関数（本物は ditto。署名・拡張属性・リンクを保つ）。
type CopyTree func(ctx context.Context, src, dst string) error

// exchange は a と b を原子的に入れ替える（差し替えるのはテスト）。この環境で使えなければエラー（呼び出し側が 2 段階にする）。
var exchange = exchangePaths

// SwapApp は current の .app を newApp の内容に入れ替える。同じ場所の隣に新しい版を写してから、今の版を脇へ寄せ、新しい版を所定の名前に
// 動かす。途中で失敗したら今の版に戻す（元の版のまま使い続けられる）。書けない場所（管理者権限が要る場所）は、最初の写しで失敗する。
func SwapApp(ctx context.Context, current, newApp string, copyTree CopyTree) error {
	parent, name := filepath.Dir(current), filepath.Base(current)
	staging := filepath.Join(parent, "."+name+".update")
	old := filepath.Join(parent, "."+name+".old")
	// 前の試みの残り
	_ = os.RemoveAll(staging)
	_ = os.RemoveAll(old)
	if err := copyTree(ctx, newApp, staging); err != nil {
		_ = os.RemoveAll(staging)
		return fmt.Errorf("copy new app: %w", err)
	}
	// 入れ替えの途中で落ちても本体が無くならないよう、取り替えを 1 回の操作でできる環境（macOS の APFS。renamex_np の RENAME_SWAP）では、
	// 今の .app と新しい .app を原子的に入れ替える。できなければ、下の 2 段階（脇へ寄せる → 置く。失敗したら戻す）にする。
	if err := exchange(staging, current); err == nil {
		_ = os.RemoveAll(staging) // 入れ替えたあと staging にあるのは古い版。使用中で消せなくても、次の入れ替えの前に消す
		return nil
	}
	if err := os.Rename(current, old); err != nil {
		_ = os.RemoveAll(staging)
		return fmt.Errorf("move current app aside: %w", err)
	}
	if err := os.Rename(staging, current); err != nil {
		rerr := os.Rename(old, current) // 今の版に戻す
		_ = os.RemoveAll(staging)
		return fmt.Errorf("move new app into place: %w", errors.Join(err, rerr))
	}
	_ = os.RemoveAll(old) // 使用中で消せなくても、次の入れ替えの前に消す
	return nil
}

// RelaunchCommand は、このプロセス（pid）が終わるのを待ってから app を新しいインスタンスで開くコマンド（/bin/sh）。
// 古いプロセスが残っているうちに新しい版を起動すると、同じデータ領域の起動ロックで断られるため、終わりを待つ（最大 30 秒）。
func RelaunchCommand(pid int, app string) (name string, args []string) {
	const script = `n=0; while kill -0 "$1" 2>/dev/null && [ "$n" -lt 150 ]; do n=$((n+1)); sleep 0.2; done; exec /usr/bin/open -n "$2"`
	return "/bin/sh", []string{"-c", script, "sh", strconv.Itoa(pid), app}
}

// MacEnv は macOS の入れ替えが外に頼るもの（テストは偽物を渡す）。
type MacEnv struct {
	// Run は外部コマンドを実行して終わりを待つ（codesign）。
	Run func(ctx context.Context, name string, args ...string) error
	// Copy は .app のコピー（ditto）。
	Copy CopyTree
	// Start は外部コマンドを切り離して起動する（待たない）。
	Start func(name string, args ...string) error
	// App は今動いている .app。PID は今のプロセス。
	App string
	PID int
}

// InstallMac は zip（ditto でステープル済みの .app を固めたもの）を展開 → codesign で検査 → .app を入れ替え → 新しい版の起動を頼む。
// 検査に通らなければ入れ替えない。入れ替えのあと起動を頼めなかったときはエラーを返す（呼び出し側はアプリを終了せず、install_failed を報告する。
// 入れ替えは済んでいるので、次に開けば新しい版）。
func InstallMac(ctx context.Context, e MacEnv, zipFile string) error {
	work := filepath.Join(filepath.Dir(zipFile), "extract")
	_ = os.RemoveAll(work)
	defer func() { _ = os.RemoveAll(work) }()
	if err := ExtractZip(zipFile, work, maxExtractBytes); err != nil {
		return fmt.Errorf("extract update: %w", err)
	}
	newApp, err := FindApp(work)
	if err != nil {
		return err
	}
	if err := e.Run(ctx, "/usr/bin/codesign", "--verify", "--deep", "--strict", newApp); err != nil {
		return fmt.Errorf("verify signature: %w", err)
	}
	if err := SwapApp(ctx, e.App, newApp, e.Copy); err != nil {
		return err
	}
	name, args := RelaunchCommand(e.PID, e.App)
	if err := e.Start(name, args...); err != nil {
		return fmt.Errorf("%w: %w", ErrRelaunch, err)
	}
	return nil
}
