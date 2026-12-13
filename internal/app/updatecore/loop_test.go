package updatecore_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appdeps "github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/app/updatecore"
	"github.com/ousiassllc/nefos-inbox/internal/events"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

// tickerFor は手動で刻める ticker を Deps に差し込む。
func tickerFor(a *autoUpdateEnv) chan time.Time {
	ch := make(chan time.Time)
	a.Deps.UpdateTicker = func() (<-chan time.Time, func()) { return ch, func() {} }
	return ch
}

func runLoop(t *testing.T, a *autoUpdateEnv) (cancel context.CancelFunc, done <-chan struct{}) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	d := make(chan struct{})
	go func() { defer close(d); updatecore.NewLoop((*appdeps.Deps)(a.Deps)).Run(ctx) }()
	t.Cleanup(func() { cancel(); <-d })
	return cancel, d
}

func waitAvailable(t *testing.T, a *autoUpdateEnv, n int) []events.UpdateAvailablePayload {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	got := a.Events.Wait(ctx, events.UpdateAvailable, n)
	require.GreaterOrEqual(t, len(got), n, "update:available が %d 回発行されること", n)
	out := make([]events.UpdateAvailablePayload, len(got))
	for i, g := range got {
		out[i] = g.Payload.(events.UpdateAvailablePayload)
	}
	return out
}

// 起動時（startup）と周期（periodic）に確認し、新しい版を update:available で知らせる。自動アップデートが有効なら先読みも進む。
func TestUpdateLoopChecksAtStartAndOnTick(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.3.0")
	tick := tickerFor(a)
	cancel, done := runLoop(t, a)

	got := waitAvailable(t, a, 1)
	assert.Equal(t, events.UpdateAvailablePayload{Version: "0.3.0", CurrentVersion: "0.1.0", Notes: "## 変更点\n- 速くなった", Size: 16}, got[0])
	a.waitStage(t, events.UpdateStageReady)

	tick <- time.Now() // ループが次の確認待ちに入っていれば受け取る
	waitAvailable(t, a, 2)
	assert.Equal(t, []licensing.UpdateTrigger{licensing.TriggerStartup, licensing.TriggerPeriodic}, a.Licensing.Triggers)

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Loop.Run が ctx キャンセルで終了しない")
	}
}

// 「あとで」にした版は、次の周期でも知らせない。
func TestUpdateLoopDoesNotEmitSkippedVersion(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.3.0")
	tick := tickerFor(a)
	runLoop(t, a)
	waitAvailable(t, a, 1)
	require.NoError(t, a.Svc.SkipUpdate(t.Context(), "0.3.0"))

	tick <- time.Now()
	tick <- time.Now() // 受け取られた時点で、1 回目の周期の確認は完了している
	assert.Len(t, a.Events.Named(events.UpdateAvailable), 1)
}

func TestUpdateLoopSkipsWhenDisabled(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.3.0")
	tick := tickerFor(a)
	require.NoError(t, a.Svc.SetUpdateCheckEnabled(t.Context(), false))
	runLoop(t, a)

	tick <- time.Now() // 受け取られた時点で、起動時の確認は完了している
	tick <- time.Now()
	assert.Zero(t, a.Licensing.UpdateCheckCount(), "無効なら通信しない")
	assert.Empty(t, a.Events.Named(events.UpdateAvailable))
}

func TestUpdateLoopDoesNotEmitForSameVersion(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.1.0")
	tick := tickerFor(a)
	runLoop(t, a)

	tick <- time.Now()
	tick <- time.Now()
	assert.GreaterOrEqual(t, a.Licensing.UpdateCheckCount(), 2, "有効なら確認する")
	assert.Empty(t, a.Events.Named(events.UpdateAvailable), "同じ版では発行しない")
}

// 確認に失敗しても（通信できない・5xx・ライセンスの未有効）、ループは続き、次の周期で知らせる。
func TestUpdateLoopSurvivesCheckFailure(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.3.0")
	tick := tickerFor(a)
	good, _ := a.Licensing.Update, 0
	a.Licensing.SetUpdate(good, licensing.ErrNotActivated)
	runLoop(t, a)
	tick <- time.Now() // 失敗した起動時確認の後でも次の周期を受け取る
	a.Licensing.SetUpdate(good, nil)
	tick <- time.Now()
	waitAvailable(t, a, 1)
}

// 起動時に、前の起動の入れ替えの結果を報告する。
func TestUpdateLoopReportsPendingAtStart(t *testing.T) {
	a := newAutoUpdateEnv(t, "")
	_, err := a.Svc.CheckForUpdate(t.Context())
	require.NoError(t, err)
	tickerFor(a)
	require.NoError(t, saveTestPending(a))
	runLoop(t, a)

	require.Eventually(t, func() bool { return len(a.Licensing.Reported()) == 1 }, 5*time.Second, 10*time.Millisecond)
	assert.Equal(t, licensing.UpdateInstallFailed, a.Licensing.Reported()[0].Result)
}
