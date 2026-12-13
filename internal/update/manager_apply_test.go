package update_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/update"
)

func TestManagerApplyOnExit(t *testing.T) {
	prepared := func(t *testing.T) *managerEnv {
		e := newManagerEnv(t, "0.1.0")
		_, err := e.m.Prepare(t.Context(), release("0.2.0"))
		require.NoError(t, err)
		return e
	}

	t.Run("利用者が選ぶまで入れ替えない（自動では入れない）", func(t *testing.T) {
		e := prepared(t)
		started, err := e.m.ApplyOnExit()
		require.NoError(t, err)
		assert.False(t, started)
		assert.Empty(t, e.launches)
		assert.NotNil(t, e.m.State().Staged)
	})
	t.Run("利用者が選べば終了時に入れ替え、前の版と入れる版を記録する", func(t *testing.T) {
		e := prepared(t)
		require.NoError(t, e.m.RequestRestart())
		started, err := e.m.ApplyOnExit()
		require.NoError(t, err)
		assert.True(t, started)
		assert.Equal(t, []string{filepath.Join(e.dir, stagedName("0.2.0"))}, e.launches)
		p, ok := e.m.LoadPending()
		require.True(t, ok)
		assert.Equal(t, update.Pending{From: "0.1.0", To: "0.2.0"}, p)
	})
	t.Run("更新が無ければ何もしない", func(t *testing.T) {
		e := newManagerEnv(t, "0.1.0")
		started, err := e.m.ApplyOnExit()
		require.NoError(t, err)
		assert.False(t, started)
		assert.Empty(t, e.launches)
		require.ErrorIs(t, e.m.RequestRestart(), update.ErrNoUpdate)
	})
	t.Run("送信中・下書きの保存中は入れ替えず、終わってからなら入れ替える", func(t *testing.T) {
		e := prepared(t)
		e.busy = true
		require.ErrorIs(t, e.m.RequestRestart(), update.ErrBusy)

		e.busy = false
		require.NoError(t, e.m.RequestRestart())
		e.busy = true // 選んだあとに送信が始まった
		started, err := e.m.ApplyOnExit()
		require.ErrorIs(t, err, update.ErrBusy)
		assert.False(t, started)
		assert.Empty(t, e.launches)
		assert.NotNil(t, e.m.State().Staged, "ファイルは残る")

		e.busy = false
		started, err = e.m.ApplyOnExit()
		require.NoError(t, err)
		assert.True(t, started)
	})
	t.Run("入れ替えの直前に照合し直し、合わなければ捨てる", func(t *testing.T) {
		e := prepared(t)
		require.NoError(t, e.m.RequestRestart())
		st := e.m.State().Staged
		require.NoError(t, os.WriteFile(st.Path, []byte("tampered"), 0o600))
		started, err := e.m.ApplyOnExit()
		require.ErrorIs(t, err, update.ErrChecksumMismatch)
		assert.False(t, started)
		assert.Empty(t, e.launches)
		assert.NoFileExists(t, st.Path)
		assert.Nil(t, e.m.State().Staged)
	})
	t.Run("ファイルが消えていても入れ替えない", func(t *testing.T) {
		e := prepared(t)
		require.NoError(t, e.m.RequestRestart())
		require.NoError(t, os.Remove(e.m.State().Staged.Path))
		started, err := e.m.ApplyOnExit()
		require.Error(t, err)
		assert.False(t, started)
		assert.Empty(t, e.launches)
	})
	t.Run("入れ替えを始められなければ失敗を返し、記録を残さない（今の版のまま終了する）", func(t *testing.T) {
		e := prepared(t)
		require.NoError(t, e.m.RequestRestart())
		e.launchEr = errors.New("boom")
		started, err := e.m.ApplyOnExit()
		require.Error(t, err)
		assert.False(t, started)
		assert.Contains(t, update.UserMessage(err), "更新できませんでした")
		_, ok := e.m.LoadPending()
		assert.False(t, ok, "始められなかったなら記録を残さない")
	})
}

// macOS: 入れ替えは済んだが新しい版を起動できなかったときは、入れ替えの記録を残す（次の起動で installed を報告する）。
func TestManagerApplyOnExitKeepsPendingWhenOnlyRelaunchFailed(t *testing.T) {
	e := newManagerEnv(t, "0.1.0")
	_, err := e.m.Prepare(t.Context(), release("0.2.0"))
	require.NoError(t, err)
	require.NoError(t, e.m.RequestRestart())
	e.launchEr = fmt.Errorf("%w: boom", update.ErrRelaunch)

	started, err := e.m.ApplyOnExit()
	require.NoError(t, err)
	assert.True(t, started)
	p, ok := e.m.LoadPending()
	require.True(t, ok)
	assert.Equal(t, update.Pending{From: "0.1.0", To: "0.2.0"}, p)
}

// 入れ替えを選んだあとに、別の新しい版が用意されたら、選びは引き継がない（新しい版は選び直してもらう）。
func TestManagerNewerStagedVersionResetsRestartChoice(t *testing.T) {
	e := newManagerEnv(t, "0.1.0")
	_, err := e.m.Prepare(t.Context(), release("0.2.0"))
	require.NoError(t, err)
	require.NoError(t, e.m.RequestRestart())
	_, err = e.m.Prepare(t.Context(), release("0.3.0"))
	require.NoError(t, err)

	started, err := e.m.ApplyOnExit()
	require.NoError(t, err)
	assert.False(t, started)
	assert.Empty(t, e.launches)
}
