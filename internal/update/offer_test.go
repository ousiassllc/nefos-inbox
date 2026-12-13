package update_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/update"
)

// 起動時は前の更新のファイルを消すが、入れ替えの記録（次の起動の報告に使う）は残す。
func TestManagerStartupCleansStagingDirButKeepsPending(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) string {
		p := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(p, []byte("x"), 0o600))
		return p
	}
	partial := write(".update-123.tmp")
	old := write("nefos-inbox-0.2.0-windows-amd64-installer.exe")
	require.NoError(t, update.NewFilePending(dir).Save(update.Pending{From: "0.1.0", To: "0.2.0"}))

	update.NewManager(update.ManagerOptions{Current: "0.2.0", Dir: dir}).Close()

	assert.NoFileExists(t, partial)
	assert.NoFileExists(t, old)
	_, ok, err := update.NewFilePending(dir).Load()
	require.NoError(t, err)
	assert.True(t, ok)
}

// 入れ替えを始めたのに版が上がらなかった（入れ替えの失敗）ことを、次の起動で画面へ伝える。
func TestManagerDetectsIncompleteInstallOnNextStart(t *testing.T) {
	e := newManagerEnv(t, "0.1.0")
	_, err := e.m.Prepare(t.Context(), release("0.2.0"))
	require.NoError(t, err)
	require.NoError(t, e.m.RequestRestart())
	started, err := e.m.ApplyOnExit()
	require.NoError(t, err)
	require.True(t, started)
	p, ok := e.m.LoadPending()
	require.True(t, ok)
	assert.Equal(t, update.Pending{From: "0.1.0", To: "0.2.0"}, p)

	// 版が上がらないまま次の起動。
	e2 := &managerEnv{dir: e.dir, fetcher: e.fetcher}
	e2.build(t, "0.1.0")
	st := e2.m.State()
	require.NotNil(t, st.Failure)
	assert.Equal(t, "0.2.0", st.Failure.Version)
	assert.Contains(t, st.Failure.Message, "完了しませんでした")

	// 版が上がった次の起動では失敗は出ない（記録は報告のために残る。報告したら ClearPending で消す）。
	e3 := &managerEnv{dir: e.dir, fetcher: e.fetcher}
	e3.build(t, "0.2.0")
	assert.Nil(t, e3.m.State().Failure)
	_, ok = e3.m.LoadPending()
	assert.True(t, ok)
	e3.m.ClearPending()
	_, ok = e3.m.LoadPending()
	assert.False(t, ok)
}

func TestManagerOfferedAndSkip(t *testing.T) {
	e := newManagerEnv(t, "0.1.0")
	_, ok := e.m.Offered()
	assert.False(t, ok)

	e.m.SetOffered(&update.Release{Version: "0.2.0"})
	got, ok := e.m.Offered()
	require.True(t, ok)
	assert.Equal(t, "0.2.0", got.Version)

	assert.False(t, e.m.IsSkipped("0.2.0"))
	e.m.Skip("0.2.0")
	assert.True(t, e.m.IsSkipped("0.2.0"))
	assert.False(t, e.m.IsSkipped("0.3.0"), "別の版は見送らない")
	e.m.Unskip("0.2.0")
	assert.False(t, e.m.IsSkipped("0.2.0"))

	e.m.SetOffered(nil)
	_, ok = e.m.Offered()
	assert.False(t, ok)
}
