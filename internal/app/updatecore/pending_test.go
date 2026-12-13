package updatecore_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/app/apptest"
	appdeps "github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/app/updatecore"
	"github.com/ousiassllc/nefos-inbox/internal/events"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
	"github.com/ousiassllc/nefos-inbox/internal/update"
)

// 入れ替えの前に、前の版と入れる版を記録し、次の起動で installed（版が上がった）か install_failed（上がらなかった）を報告する。
func TestReportPendingAfterRestart(t *testing.T) {
	for _, tc := range []struct {
		name, nowVersion string
		want             licensing.UpdateResult
	}{
		{"新しい版で起動した", "0.2.0", licensing.UpdateInstalled},
		{"版が上がらなかった", "0.1.0", licensing.UpdateInstallFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newAutoUpdateEnv(t, "0.2.0")
			ctx := t.Context()
			_, err := a.Svc.CheckForUpdate(ctx)
			require.NoError(t, err)
			a.waitStage(t, events.UpdateStageReady)
			require.NoError(t, a.Svc.RestartToUpdate(ctx))
			require.True(t, a.applyOnExit(ctx))

			// 次の起動（版は nowVersion）。
			next := apptest.NewEnv(t)
			next.Deps.Version = tc.nowVersion
			next.Deps.Updates = update.NewManager(update.ManagerOptions{Current: tc.nowVersion, Dir: a.Dir})
			t.Cleanup(next.Deps.Updates.Close)
			updatecore.New((*appdeps.Deps)(next.Deps)).ReportPending(ctx)

			got := next.Licensing.Reported()
			require.Len(t, got, 1)
			assert.Equal(t, tc.want, got[0].Result)
			assert.Equal(t, "0.1.0", got[0].From)
			assert.Equal(t, "0.2.0", got[0].To)
			_, ok := next.Deps.Updates.LoadPending()
			assert.False(t, ok, "報告したら記録を消す")
		})
	}
}

// 報告できなければ記録を残し、次の起動でもう一度送る。キーが無い（解除した）ときは捨てる。
func TestReportPendingKeepsRecordWhenReportFails(t *testing.T) {
	a := newAutoUpdateEnv(t, "")
	require.NoError(t, update.NewFilePending(a.Dir).Save(update.Pending{From: "0.0.9", To: "0.1.0"}))
	m := update.NewManager(update.ManagerOptions{Current: "0.1.0", Dir: a.Dir})
	t.Cleanup(m.Close)
	a.Deps.Updates = m

	a.Licensing.ReportErr = errors.New("network down")
	updatecore.New((*appdeps.Deps)(a.Deps)).ReportPending(t.Context())
	_, ok := m.LoadPending()
	assert.True(t, ok, "送れなかった記録は残す")

	a.Licensing.ReportErr = licensing.ErrNotActivated
	updatecore.New((*appdeps.Deps)(a.Deps)).ReportPending(t.Context())
	_, ok = m.LoadPending()
	assert.False(t, ok, "キーが無いものは捨てる")
}
