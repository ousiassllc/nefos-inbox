package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Pending は入れ替えの直前に残す、前の版と入れる版（次の起動で installed か install_failed を報告する）。
type Pending struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// FilePending は Pending を更新ファイルの保存先のファイル pending.json（0600）に持つ。
// 設定ストア（SQLite）ではなくファイルにしたのは、入れ替えの直前に DB を開かずに書けて、古い版が書いた記録を
// 新しい版が DB のスキーマの変更に関わらず読める（版をまたぐ）ため。
type FilePending struct{ path string }

// NewFilePending は dir（更新ファイルの保存先）の記録ファイルを使う。
func NewFilePending(dir string) *FilePending {
	return &FilePending{path: filepath.Join(dir, pendingName)}
}

// Load は記録を読む。無ければ ok=false。壊れた記録はエラー（呼び出し側が捨てる）。
func (f *FilePending) Load() (p Pending, ok bool, err error) {
	raw, err := os.ReadFile(f.path) //nolint:gosec // 保存先フォルダ内の固定名
	if errors.Is(err, os.ErrNotExist) {
		return Pending{}, false, nil
	}
	if err != nil {
		return Pending{}, false, fmt.Errorf("read pending: %w", err)
	}
	if err := json.Unmarshal(raw, &p); err != nil || p.From == "" || p.To == "" {
		return Pending{}, false, errors.New("malformed pending record")
	}
	return p, true, nil
}

// Save は記録を書く（一時ファイル → rename で、書きかけを残さない）。
func (f *FilePending) Save(p Pending) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create updates dir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".pending-*.tmp")
	if err != nil {
		return fmt.Errorf("write pending: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil && !errors.Is(err, os.ErrInvalid) {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("write pending: %w", err)
	}
	_, werr := tmp.Write(raw)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("write pending: %w", err)
	}
	if err := os.Rename(tmp.Name(), f.path); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("write pending: %w", err)
	}
	return nil
}

// Clear は記録を消す（無ければ何もしない）。
func (f *FilePending) Clear() error {
	if err := os.Remove(f.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove pending: %w", err)
	}
	return nil
}
