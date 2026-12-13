//go:build !windows

package update

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// maxExtractBytes は展開してよい合計の大きさ（zip 爆弾への備え。アプリの .app は数百 MB に収まる）。
const maxExtractBytes int64 = 4 << 30

// maxLinkTarget はシンボリックリンクの宛先として読む長さの上限。
const maxLinkTarget = 4096

// ExtractZip は zipPath を dest（作る）に展開する。更新ファイルは署名で確かめ済みだが、展開は入れ替えの前の段階なので、
// 別の防御としてパスを確かめる: 絶対パス・..・空の名前（zip slip）は断る。シンボリックリンクは、宛先が展開先の中に収まる相対パスのものだけ許し、
// 通常のファイルをすべて書いたあとに作る（リンクを通ってファイルを書かない）。合計が maxBytes を超えたら断る。
// ファイルの実行権限（.app の中の実行ファイル）は保つ。
func ExtractZip(zipPath, dest string, maxBytes int64) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}
	defer func() { _ = zr.Close() }()
	if err := os.MkdirAll(dest, 0o700); err != nil {
		return fmt.Errorf("create extract dir: %w", err)
	}
	resolvedDest, err := filepath.Abs(dest)
	if err == nil {
		resolvedDest, err = filepath.EvalSymlinks(resolvedDest)
	}
	if err != nil {
		return fmt.Errorf("resolve extract dir: %w", err)
	}
	var total int64
	var links []*zip.File
	for _, f := range zr.File {
		if !filepath.IsLocal(filepath.FromSlash(f.Name)) {
			return fmt.Errorf("unsafe path in zip: %q", f.Name)
		}
		target := filepath.Join(dest, filepath.FromSlash(f.Name))
		mode := f.Mode()
		switch {
		case mode&os.ModeSymlink != 0:
			links = append(links, f)
		case f.FileInfo().IsDir():
			if err := os.MkdirAll(target, 0o700|mode.Perm()); err != nil {
				return fmt.Errorf("create dir: %w", err)
			}
		case mode.IsRegular():
			if err := writeEntry(f, target, mode.Perm(), &total, maxBytes); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported entry in zip: %q", f.Name)
		}
	}
	for _, f := range links {
		if err := writeLink(f, resolvedDest, filepath.Join(dest, filepath.FromSlash(f.Name)), f.Name); err != nil {
			return err
		}
	}
	return nil
}

func writeEntry(f *zip.File, target string, perm os.FileMode, total *int64, maxBytes int64) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}
	src, err := f.Open()
	if err != nil {
		return fmt.Errorf("open zip entry: %w", err)
	}
	defer func() { _ = src.Close() }()
	// O_EXCL: 同じ名前が 2 回出る zip・先に作ったものを上書きしない
	dst, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600|perm) //nolint:gosec // 展開先の中（ExtractZip が IsLocal で確かめたパス）
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	// 宣言された大きさではなく、実際に書いた量で数える
	n, cerr := io.Copy(dst, io.LimitReader(src, maxBytes-*total+1))
	*total += n
	if err := errors.Join(cerr, dst.Close()); err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	if *total > maxBytes {
		return errors.New("zip is too large")
	}
	return nil
}

// writeLink はシンボリックリンクを作る。リンクの連鎖（先に作ったリンクを通って、展開先の外を指すリンクを作る）を防ぐため、
// 作る前に親ディレクトリを実体のパスに解決して（resolvedDest の中か確かめ）、宛先をその実体のパスから見て展開先の中に収まる形だけ許す。
// 宛先は、先頭に .. を並べたあとは .. を含まない相対パスだけ（途中の .. はリンクを通ると字面と実体が食い違うため断る）。
func writeLink(f *zip.File, resolvedDest, target, name string) error {
	src, err := f.Open()
	if err != nil {
		return fmt.Errorf("open zip entry: %w", err)
	}
	defer func() { _ = src.Close() }()
	raw, err := io.ReadAll(io.LimitReader(src, maxLinkTarget+1))
	if err != nil || len(raw) > maxLinkTarget {
		return fmt.Errorf("unsafe symlink in zip: %q", name)
	}
	dest := filepath.FromSlash(string(raw))
	if dest == "" || filepath.IsAbs(dest) || !onlyLeadingDotDot(dest) {
		return fmt.Errorf("unsafe symlink in zip: %q", name)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(target))
	if err != nil || !within(resolvedDest, parent) || !within(resolvedDest, filepath.Join(parent, dest)) {
		return fmt.Errorf("unsafe symlink in zip: %q", name)
	}
	if err := os.Symlink(dest, target); err != nil {
		return fmt.Errorf("create symlink: %w", err)
	}
	return nil
}

// onlyLeadingDotDot は p の .. が先頭にだけ並ぶか（a/../b・a/.. は false）。
func onlyLeadingDotDot(p string) bool {
	leading := true
	for _, part := range strings.Split(filepath.ToSlash(p), "/") {
		switch part {
		case "..":
			if !leading {
				return false
			}
		case "", ".":
		default:
			leading = false
		}
	}
	return true
}

// within は path が root（と同じ・その中）か。どちらも実体のパス（シンボリックリンクを含まない）を渡す。
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}
