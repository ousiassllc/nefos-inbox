//go:build darwin

package update

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// AutoInstallSupported はこのビルドが更新ファイルの入れ替えを行えるか（Windows と macOS。NF-D03）。
const AutoInstallSupported = true

// installTimeout は入れ替え（zip の展開・.app の写し）に待つ上限。
const installTimeout = 5 * time.Minute

// NewLauncher は macOS の入れ替えを行う Launcher（zip の展開 → codesign の検査 → .app の入れ替え → 新しい版の起動の依頼）。
// Windows と違い、入れ替えはここで済ませる（アプリが終わるのを待つのは、新しい版の起動だけ）。入れ替えが済んだあとに起動を
// 頼めなかったときも、エラーを返す（入れ替えは済んでいるので、次に開けば新しい版）。
func NewLauncher() Launcher {
	return func(zipFile string) error {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("executable path: %w", err)
		}
		app, err := BundleOf(exe)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), installTimeout)
		defer cancel()
		return InstallMac(ctx, MacEnv{
			Run: func(ctx context.Context, name string, args ...string) error {
				return exec.CommandContext(ctx, name, args...).Run() //nolint:gosec // 固定のコマンドと、更新の展開先のパス
			},
			Copy: func(ctx context.Context, src, dst string) error {
				return exec.CommandContext(ctx, "/usr/bin/ditto", src, dst).Run() //nolint:gosec // 固定のコマンドと、更新の展開先・今の .app のパス
			},
			Start: func(name string, args ...string) error {
				cmd := exec.Command(name, args...) //nolint:gosec // RelaunchCommand が作る固定のコマンド
				cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
				return cmd.Start()
			},
			App: app,
			PID: os.Getpid(),
		}, zipFile)
	}
}
