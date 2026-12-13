package updatecore_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/app"
	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/app/apptest"
	appdeps "github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/app/updatecore"
	"github.com/ousiassllc/nefos-inbox/internal/events"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
	"github.com/ousiassllc/nefos-inbox/internal/update"
)

func bodySum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

const updateFile = "nefos-inbox-0.2.0-windows-amd64-installer.exe"

// autoUpdateEnv は FakeLicensing（ousiass-license の代わり）と、実際の Stager・Manager を組んだ環境。
// 入れ替えの起動は実行せず、呼び出しを記録するだけ（launched）。
type autoUpdateEnv struct {
	*apptest.Env
	Svc      *app.AppService
	Dir      string
	Busy     *appdeps.Busy
	launched []string
	quits    int
}

func newAutoUpdateEnv(t *testing.T, latest string) *autoUpdateEnv {
	t.Helper()
	e := apptest.NewEnv(t)
	a := &autoUpdateEnv{Env: e, Dir: filepath.Join(t.TempDir(), "updates"), Busy: &appdeps.Busy{}}
	if latest != "" {
		e.Licensing.SetUpdate(licensing.UpdateCheck{Available: true, Latest: &licensing.Update{
			Version: latest, Tag: "v" + latest, Notes: "## 変更点\n- 速くなった", Filename: updateFile, Size: 16,
			SHA256: bodySum(e.Licensing.DownloadBody), Signature: "sig", Kid: "upd-nefos-inbox-2026-1",
		}}, nil)
	}
	e.Deps.Busy = a.Busy
	e.Deps.RequestQuit = func() { a.quits++ }
	e.Deps.Updates = update.NewManager(update.ManagerOptions{
		Fetcher: update.NewStager(e.Licensing, a.Dir),
		Launch:  func(path string) error { a.launched = append(a.launched, path); return nil },
		Busy:    a.Busy.Active,
		OnChange: func(st update.State) {
			e.Events.Emit(events.UpdateStatus, updatecore.StatusPayload(st))
		},
		Current: e.Deps.Version, Dir: a.Dir,
	})
	t.Cleanup(e.Deps.Updates.Close)
	a.Svc = app.NewAppService(e.Deps)
	return a
}

func requireCode(t *testing.T, want string, err error) {
	t.Helper()
	require.Error(t, err)
	var ae *apperr.Error
	require.True(t, errors.As(err, &ae), "apperr.Error ではない: %v", err)
	require.Equal(t, want, ae.Code)
}

func (a *autoUpdateEnv) applyOnExit(ctx context.Context) bool {
	return updatecore.New((*appdeps.Deps)(a.Deps)).ApplyOnExit(ctx)
}

// waitStage は update:status が stage になるまで待つ（上限つき）。
func (a *autoUpdateEnv) waitStage(t *testing.T, stage string) events.UpdateStatusPayload {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	for n := 1; ; n++ {
		got := a.Events.Wait(ctx, events.UpdateStatus, n)
		require.GreaterOrEqual(t, len(got), n, "update:status が %s にならない", stage)
		if p := got[n-1].Payload.(events.UpdateStatusPayload); p.Stage == stage {
			return p
		}
	}
}

func (a *autoUpdateEnv) files(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(a.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	require.NoError(t, err)
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// 新しい版の確認（手動）→ 先読みのダウンロード → 利用者が選ぶまで入れ替えない → 選ぶと終了時に入れ替える。
func TestAutoUpdateDetectDownloadApply(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.2.0")
	ctx := t.Context()

	info, err := a.Svc.CheckForUpdate(ctx)
	require.NoError(t, err)
	assert.Equal(t, dto.UpdateInfo{Available: true, Version: "0.2.0", CurrentVersion: "0.1.0", Notes: "## 変更点\n- 速くなった", Size: 16}, info)
	assert.Equal(t, []licensing.UpdateTrigger{licensing.TriggerManual}, a.Licensing.Triggers)

	ready := a.waitStage(t, events.UpdateStageReady)
	assert.Equal(t, "0.2.0", ready.Version)
	assert.Equal(t, []string{updateFile}, a.files(t))

	assert.False(t, a.applyOnExit(ctx), "自動では入れ替えない（利用者が選ぶまで）")
	assert.Empty(t, a.launched)

	require.NoError(t, a.Svc.RestartToUpdate(ctx))
	assert.Equal(t, 1, a.quits, "終了を要求する")
	assert.True(t, a.applyOnExit(ctx))
	assert.Equal(t, []string{filepath.Join(a.Dir, updateFile)}, a.launched)
}

// 自動アップデートがオフなら、確認では先読みせず、「今すぐ更新」でダウンロードして入れ替える。
func TestInstallUpdateDownloadsOnDemandWhenAutoOff(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.2.0")
	ctx := t.Context()
	require.NoError(t, a.Svc.SetAutoUpdateEnabled(ctx, false))

	_, err := a.Svc.CheckForUpdate(ctx)
	require.NoError(t, err)
	a.Deps.Updates.Close() // 先読みがあれば終わりを待つ
	assert.Empty(t, a.Licensing.DownloadedDirs, "先読みしない")
	requireCode(t, apperr.Validation, a.Svc.RestartToUpdate(ctx)) // まだ用意できていない

	require.NoError(t, a.Svc.InstallUpdate(ctx))
	assert.Equal(t, []string{a.Dir}, a.Licensing.DownloadedDirs)
	assert.Equal(t, 1, a.quits)
	assert.True(t, a.applyOnExit(ctx))
	assert.Len(t, a.launched, 1)
}

func TestInstallUpdateWithoutOffer(t *testing.T) {
	a := newAutoUpdateEnv(t, "")
	requireCode(t, apperr.Validation, a.Svc.InstallUpdate(t.Context()))
	assert.Zero(t, a.quits)
}

// 検証に合わないファイルは使わず（SDK が捨てて報告する）、入れ替えず、今の版のまま使える。理由は画面へ知らせる。
func TestInstallUpdateVerifyFailureKeepsRunning(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.2.0")
	ctx := t.Context()
	a.Licensing.DownloadErr = licensing.ErrUpdateVerify
	require.NoError(t, a.Svc.SetAutoUpdateEnabled(ctx, false))
	_, err := a.Svc.CheckForUpdate(ctx)
	require.NoError(t, err)

	err = a.Svc.InstallUpdate(ctx)
	requireCode(t, apperr.Validation, err)
	var ae *apperr.Error
	require.ErrorAs(t, err, &ae)
	assert.Contains(t, ae.Message, "更新ファイルを確認できなかったため中止しました")
	assert.Zero(t, a.quits)
	assert.False(t, a.applyOnExit(ctx))
	assert.Empty(t, a.launched)
	assert.Empty(t, a.files(t))
}

func TestRestartToUpdateRefusedWhileBusy(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.2.0")
	ctx := t.Context()
	_, err := a.Svc.CheckForUpdate(ctx)
	require.NoError(t, err)
	a.waitStage(t, events.UpdateStageReady)

	end := a.Busy.Begin() // 送信中・下書きの保存中
	requireCode(t, apperr.Validation, a.Svc.RestartToUpdate(ctx))
	requireCode(t, apperr.Validation, a.Svc.InstallUpdate(ctx))
	assert.Zero(t, a.quits)
	assert.False(t, a.applyOnExit(ctx), "送信中は終了時にも入れ替えない")

	end()
	require.NoError(t, a.Svc.RestartToUpdate(ctx))
	assert.True(t, a.applyOnExit(ctx))
}

// 「あとで」: 同じ版は知らせず（Offer が空）、skipped を報告する。手動の確認では、もう一度見せる。
func TestSkipUpdate(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.2.0")
	ctx := t.Context()
	require.NoError(t, a.Svc.SetAutoUpdateEnabled(ctx, false))
	_, err := a.Svc.CheckForUpdate(ctx)
	require.NoError(t, err)
	offer, err := a.Svc.GetUpdateOffer(ctx)
	require.NoError(t, err)
	assert.True(t, offer.Available)

	require.NoError(t, a.Svc.SkipUpdate(ctx, "0.2.0"))
	offer, _ = a.Svc.GetUpdateOffer(ctx)
	assert.False(t, offer.Available)
	assert.Equal(t, []apptest.ReportedUpdate{{From: "0.1.0", To: "0.2.0", Result: licensing.UpdateSkipped}}, a.Licensing.Reported())

	require.NoError(t, a.Svc.SkipUpdate(ctx, "9.9.9"), "知らせていない版は何もしない")
	assert.Len(t, a.Licensing.Reported(), 1)

	info, err := a.Svc.CheckForUpdate(ctx) // 手動の確認
	require.NoError(t, err)
	assert.True(t, info.Available)
	offer, _ = a.Svc.GetUpdateOffer(ctx)
	assert.True(t, offer.Available)
}

// saveTestPending は、前の起動が 0.2.0 への入れ替えを始めて、版が上がらなかった（今は 0.1.0）記録を作る。
func saveTestPending(a *autoUpdateEnv) error {
	return update.NewFilePending(a.Dir).Save(update.Pending{From: "0.1.0", To: "0.2.0"})
}
