package app

import (
	"context"

	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

// SetUpdateCheckEnabled は更新確認のオン／オフを保存する。オフなら通信せず、用意済みの更新も入れ替えない。
// アプリ内の更新確認を持たない OS（Android）では UNSUPPORTED。
func (s *AppService) SetUpdateCheckEnabled(ctx context.Context, enabled bool) error {
	return s.updates.SetCheckEnabled(ctx, enabled)
}

// SetAutoUpdateEnabled は自動アップデート（新しい版を先にダウンロードして検証しておく）のオン／オフを保存する。
// オフにすると、用意済みの更新ファイルを捨て、以後は「今すぐ更新」を押したときにダウンロードを始める。
// 入れ替えを行わないビルドでは UNSUPPORTED。
func (s *AppService) SetAutoUpdateEnabled(ctx context.Context, enabled bool) error {
	return s.updates.SetAutoEnabled(ctx, enabled)
}

// GetUpdateStatus は自動アップデートの現在の状態（ダウンロード中・入れ替え待ち・失敗・なし）を返す。
func (s *AppService) GetUpdateStatus(_ context.Context) (dto.UpdateStatus, error) {
	return s.updates.Status(), nil
}

// GetUpdateOffer は知らせるべき新しい版を返す（通信しない。起動時の確認の結果の読み出し）。「あとで」にした版は {available:false}。
func (s *AppService) GetUpdateOffer(_ context.Context) (dto.UpdateInfo, error) {
	return s.updates.Offer(), nil
}

// RestartToUpdate は「再起動して更新」。ダウンロードと検証が済んだ更新があるときに、アプリを終了して入れ替え、
// 新しい版を起動する。送信中・下書きの保存中は VALIDATION（入れ替えない）。
func (s *AppService) RestartToUpdate(_ context.Context) error { return s.updates.RestartToUpdate() }

// InstallUpdate は「今すぐ更新」（L-04）。知らせた新しい版をダウンロードして検証し（済んでいれば省く）、アプリを終了して入れ替える。
// 検証に合わなければ入れ替えない（VALIDATION。今の版のまま使える）。送信中・下書きの保存中も VALIDATION。
func (s *AppService) InstallUpdate(ctx context.Context) error { return s.updates.Install(ctx) }

// SkipUpdate は「あとで」（L-04）。同じ版は次の起動まで知らせず、skipped を報告する。
func (s *AppService) SkipUpdate(ctx context.Context, version string) error {
	s.updates.Skip(ctx, version)
	return nil
}

// CheckForUpdate は更新確認を今すぐ行う（手動。L-03 の「更新を確認」。サーバーには manual として伝わる）。新しい版があり自動アップデートが
// 有効なら、更新ファイルのダウンロードと検証も始める（応答は待たない）。無効のとき（アプリ内の更新確認を持たない OS を含む）、
// および開発ビルド・nightly・更新用の公開鍵が無いビルドのときは通信せず {available:false}。失敗は OFFLINE（更新を確認できませんでした）。
// ライセンスを有効にしていないときは VALIDATION（キーが無いと更新を確認できない）。
func (s *AppService) CheckForUpdate(ctx context.Context) (dto.UpdateInfo, error) {
	return s.updates.Check(ctx, licensing.TriggerManual)
}
