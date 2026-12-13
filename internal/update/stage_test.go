package update_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/licensing"
	"github.com/ousiassllc/nefos-inbox/internal/update"
)

type fakeDownloader struct {
	got  licensing.Update
	dir  string
	path string
	err  error
}

func (f *fakeDownloader) DownloadUpdate(_ context.Context, u licensing.Update, dir string) (string, error) {
	f.got, f.dir = u, dir
	return f.path, f.err
}

func TestStagerStage(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "updates")
	u := licensing.Update{Version: "0.2.0", SHA256: sum(fileBody)}
	dl := &fakeDownloader{path: filepath.Join(dir, "x.bin")}

	got, err := update.NewStager(dl, dir).Stage(t.Context(), update.Release{Version: "0.2.0", Update: u})
	require.NoError(t, err)
	assert.Equal(t, update.Staged{Version: "0.2.0", Path: dl.path, SHA256: u.SHA256}, got, "検証したハッシュを入れ替えの直前の照合に残す")
	assert.Equal(t, u, dl.got)
	assert.Equal(t, dir, dl.dir)
	st, err := os.Stat(dir)
	require.NoError(t, err)
	if runtime.GOOS != "windows" { // Windows にはパーミッションのビットが無い
		assert.Equal(t, os.FileMode(0o700), st.Mode().Perm(), "保存先は利用者だけが読める")
	}
}

func TestStagerStagePassesVerifyFailureThrough(t *testing.T) {
	dl := &fakeDownloader{err: licensing.ErrUpdateVerify}
	_, err := update.NewStager(dl, t.TempDir()).Stage(t.Context(), update.Release{Version: "0.2.0"})
	require.ErrorIs(t, err, licensing.ErrUpdateVerify)
	assert.Contains(t, update.UserMessage(err), "更新ファイルを確認できなかった")
}
