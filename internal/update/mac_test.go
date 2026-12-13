//go:build !windows

package update

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

type macFake struct {
	ran      [][]string
	runErr   error
	started  [][]string
	copyErr  error
	startErr error
}

func (m *macFake) env(app string) MacEnv {
	return MacEnv{
		Run: func(_ context.Context, name string, args ...string) error {
			m.ran = append(m.ran, append([]string{name}, args...))
			return m.runErr
		},
		Copy: func(ctx context.Context, src, dst string) error {
			if m.copyErr != nil {
				return m.copyErr
			}
			return copyDir(ctx, src, dst)
		},
		Start: func(name string, args ...string) error {
			m.started = append(m.started, append([]string{name}, args...))
			return m.startErr
		},
		App: app, PID: 99,
	}
}

func newMacZip(t *testing.T, version string) string {
	return makeZip(t,
		zipEntry{name: "Nefos Inbox.app/", mode: fs.ModeDir | 0o755},
		zipEntry{name: "Nefos Inbox.app/Contents/", mode: fs.ModeDir | 0o755},
		zipEntry{name: "Nefos Inbox.app/Contents/version", body: version},
	)
}

// zip を展開 → codesign --verify --deep --strict → 入れ替え → 起動の依頼、の順。
func TestInstallMac(t *testing.T) {
	apps := t.TempDir()
	cur := writeApp(t, apps, "Nefos Inbox.app", "old")
	m := &macFake{}
	if err := InstallMac(t.Context(), m.env(cur), newMacZip(t, "new")); err != nil {
		t.Fatal(err)
	}
	if got := readVersion(t, cur); got != "new" {
		t.Errorf("version = %q", got)
	}
	if len(m.ran) != 1 || m.ran[0][0] != "/usr/bin/codesign" || !slices.Equal(m.ran[0][1:4], []string{"--verify", "--deep", "--strict"}) || !strings.HasSuffix(m.ran[0][4], "Nefos Inbox.app") {
		t.Errorf("codesign = %q", m.ran)
	}
	if len(m.started) != 1 || m.started[0][0] != "/bin/sh" || m.started[0][4] != "99" || m.started[0][5] != cur {
		t.Errorf("relaunch = %q", m.started)
	}
}

// 署名の検査に通らなければ入れ替えない（起動も頼まない）。
func TestInstallMacDoesNotSwapWhenVerificationFails(t *testing.T) {
	cur := writeApp(t, t.TempDir(), "Nefos Inbox.app", "old")
	m := &macFake{runErr: errors.New("a sealed resource is missing or invalid")}
	if err := InstallMac(t.Context(), m.env(cur), newMacZip(t, "new")); err == nil {
		t.Fatal("成功した")
	}
	if got := readVersion(t, cur); got != "old" || len(m.started) != 0 {
		t.Errorf("version=%q started=%v", got, m.started)
	}
}

// 書けない場所などで入れ替えに失敗したら、今の版のまま・起動も頼まない。
func TestInstallMacKeepsCurrentWhenSwapFails(t *testing.T) {
	cur := writeApp(t, t.TempDir(), "Nefos Inbox.app", "old")
	m := &macFake{copyErr: errors.New("permission denied")}
	if err := InstallMac(t.Context(), m.env(cur), newMacZip(t, "new")); err == nil {
		t.Fatal("成功した")
	}
	if got := readVersion(t, cur); got != "old" || len(m.started) != 0 {
		t.Errorf("version=%q started=%v", got, m.started)
	}
}

// 新しい版の起動を頼めなかったら、エラーを返す（呼び出し側はアプリを終了せず、install_failed を報告する）。入れ替えは済んでいる。
func TestInstallMacReportsRelaunchFailure(t *testing.T) {
	cur := writeApp(t, t.TempDir(), "Nefos Inbox.app", "old")
	m := &macFake{startErr: errors.New("fork/exec: operation not permitted")}
	if err := InstallMac(t.Context(), m.env(cur), newMacZip(t, "new")); err == nil {
		t.Fatal("起動を頼めなかったのに成功した")
	}
	if got := readVersion(t, cur); got != "new" {
		t.Errorf("version = %q", got)
	}
}
