// Package update は ousiass-license 経由の自動アップデート（NF-D03）のうち、アプリ側が持つ部分を提供する。
// 更新の確認・ダウンロード・大きさ/ハッシュ/署名の検証・適用結果の報告は SDK（internal/licensing）が行い、
// ここは、検証済みの更新ファイルの用意（Stager）・状態（Manager）・入れ替えの指示（Launcher。Windows はインストーラーの起動、
// macOS は .app の差し替え）・入れ替えの直前の記録（FilePending）を持つ。
package update

import (
	"context"

	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

// Release は ousiass-license が知らせた新しい版（この OS・arch 向けの更新ファイル 1 つ）。
type Release struct {
	Version string // 先頭の v を除いたもの（X.Y.Z）
	Update  licensing.Update
}

// Downloader は更新ファイルの取得と検証（licensing.Client が満たす）。
type Downloader interface {
	// DownloadUpdate は u を dir に取得し、大きさ・ハッシュ・署名を確かめたファイルのパスを返す。合わなければ licensing.ErrUpdateVerify。
	DownloadUpdate(ctx context.Context, u licensing.Update, dir string) (string, error)
}
