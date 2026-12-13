package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ErrChecksumMismatch は用意した更新ファイルが、検証したときのハッシュと一致しなくなったことを表す（入れ替えの直前の取り直し）。
var ErrChecksumMismatch = errors.New("update: 用意した更新ファイルのハッシュが、検証したときの値と一致しません")

// pendingName は入れ替えの直前の記録のファイル名（pending.go）。cleanStaging が消さない。
const pendingName = "pending.json"

// Staged はダウンロードと検証（大きさ・SHA-256・署名）が済み、入れ替えを待つ更新ファイル。
type Staged struct {
	Version string
	Path    string
	SHA256  string // 検証した小文字の 16 進
}

// Stager は Release の更新ファイルを保存先へダウンロードして検証する。
type Stager struct {
	dl  Downloader
	dir string
}

// NewStager は Stager を作る。dir は更新ファイルの保存先（作成する。利用者のデータ配下の専用フォルダ）。
func NewStager(dl Downloader, dir string) *Stager { return &Stager{dl: dl, dir: dir} }

// Stage は rel の更新ファイルを dir へダウンロードして検証する。検証に失敗したファイルは残らない（SDK が消し、verify_failed を報告する）。
func (s *Stager) Stage(ctx context.Context, rel Release) (Staged, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return Staged{}, fmt.Errorf("update: 保存先を作れません: %w", err)
	}
	path, err := s.dl.DownloadUpdate(ctx, rel.Update, s.dir)
	if err != nil {
		return Staged{}, err
	}
	return Staged{Version: rel.Version, Path: path, SHA256: rel.Update.SHA256}, nil
}

// hashFile は path の SHA-256（小文字の 16 進）を返す。
func hashFile(path string) (string, error) {
	f, err := os.Open(path) //nolint:gosec // 保存先フォルダ内のファイル
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// cleanStaging は dir の、前の更新のファイル（取得したファイル・途中のファイル・展開したもの）を消す。入れ替えの直前の記録
// （pending.json）は残す（次の起動の報告に使う）。用意済みの更新は起動をまたがないので、残っているものはすべて不要。
// 消せないファイル（入れ替えを終えたばかりで使用中のインストーラーなど）は、次の起動で消す。
func cleanStaging(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.Name() == pendingName {
			continue
		}
		_ = os.RemoveAll(filepath.Join(dir, e.Name()))
	}
}
