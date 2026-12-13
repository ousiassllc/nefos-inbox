// Package updatecore は ousiass-license 経由の更新確認（NF-D03）と、自動アップデート（新しい版のダウンロード・検証・入れ替え・結果の報告）。
// 新しい版は利用者が確認してから入れる（自動では入れず、強制もしない）。
// internal/app のファイル数・行数の上限のためサブパッケージにしている（AIService の aicore と同じ）。
// AppService（バインディング）と main の終了処理・定期確認ループが使う。
package updatecore

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/events"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
	"github.com/ousiassllc/nefos-inbox/internal/store"
	"github.com/ousiassllc/nefos-inbox/internal/update"
)

// DirName はデータフォルダの下の、更新ファイル（ダウンロードしたインストーラー・zip）と入れ替えの記録の保存先フォルダ名。
const DirName = "updates"

// Service は更新確認・自動アップデートの設定と操作。
type Service struct{ d *deps.Deps }

// New は Service を作る。
func New(d *deps.Deps) *Service { return &Service{d: d} }

func (s *Service) log() *slog.Logger {
	if s.d.Logger != nil {
		return s.d.Logger
	}
	return slog.Default()
}

// readBool は真偽の設定を読む。未設定・壊れた値は def。
func (s *Service) readBool(ctx context.Context, key string, def bool) (bool, error) {
	raw, ok, err := s.d.Store.GetSetting(ctx, key)
	if err != nil {
		return false, apperr.FromInfra(err, "")
	}
	if !ok {
		return def, nil
	}
	v, perr := strconv.ParseBool(raw)
	if perr != nil {
		return def, nil
	}
	return v, nil
}

func (s *Service) writeBool(ctx context.Context, key string, v bool) error {
	if err := s.d.Store.SetSetting(ctx, key, strconv.FormatBool(v)); err != nil {
		return apperr.FromInfra(err, "")
	}
	return nil
}

// CheckEnabled は更新確認の設定（未設定は有効）。アプリ内の更新確認を持たない機能構成（Android）では、保存値にかかわらず常に無効。
func (s *Service) CheckEnabled(ctx context.Context) (bool, error) {
	if !s.d.Capabilities.SupportsAutoUpdate {
		return false, nil
	}
	return s.readBool(ctx, store.SettingUpdateCheck, true)
}

// SetCheckEnabled は更新確認のオン／オフを保存する。オフなら用意済みの更新も入れ替えない。
func (s *Service) SetCheckEnabled(ctx context.Context, enabled bool) error {
	if !s.d.Capabilities.SupportsAutoUpdate {
		return apperr.New(apperr.Unsupported, "この端末ではアプリ内の更新確認を使えません。")
	}
	if err := s.writeBool(ctx, store.SettingUpdateCheck, enabled); err != nil {
		return err
	}
	if !enabled && s.d.Updates != nil {
		s.d.Updates.Discard()
		s.d.Updates.SetOffered(nil)
	}
	return nil
}

// Supported はこのビルドが新しい版のダウンロードと入れ替えを行えるか（正式版の Windows・macOS 版で、更新用の公開鍵がある）。
func (s *Service) Supported() bool { return s.d.Updates != nil }

// AutoEnabled は自動アップデートの設定（未設定は有効）。オンなら新しい版を先にダウンロードして検証しておく（入れ替えは利用者が選んだときだけ）。
// 入れ替えを行わないビルドでは、保存値にかかわらず常に無効。
func (s *Service) AutoEnabled(ctx context.Context) (bool, error) {
	if s.d.Updates == nil {
		return false, nil
	}
	return s.readBool(ctx, store.SettingAutoUpdate, true)
}

// SetAutoEnabled は自動アップデートのオン／オフを保存する。オフにすると、用意済みの更新ファイルを捨て、
// 以後は「今すぐ更新」を押したときにダウンロードを始める。入れ替えを行わないビルドでは UNSUPPORTED。
func (s *Service) SetAutoEnabled(ctx context.Context, enabled bool) error {
	if s.d.Updates == nil {
		return apperr.New(apperr.Unsupported, "この端末では自動アップデートを使えません。")
	}
	if err := s.writeBool(ctx, store.SettingAutoUpdate, enabled); err != nil {
		return err
	}
	if !enabled {
		s.d.Updates.Discard()
	}
	return nil
}

// Check は更新の確認を行う。trigger は ousiass-license の集計に使う（startup・manual・periodic）。
// 無効のとき（更新確認の設定がオフ・更新を行わないビルド・開発ビルド・nightly）は通信せず {available:false}。新しい版があれば覚えて
// （Offer）、自動アップデートが有効なら、更新ファイルのダウンロードと検証も始める（応答は待たない。進みは update:status で伝える）。
// 更新 API のエラーでライセンスは失効せず、アプリの利用も止めない。手動（TriggerManual）の失敗だけは呼び出し元へ返す。
func (s *Service) Check(ctx context.Context, trigger licensing.UpdateTrigger) (dto.UpdateInfo, error) {
	if s.d.Updates == nil || s.d.Licensing.Info().UpdateOff != licensing.UpdateOn {
		return dto.UpdateInfo{}, nil
	}
	enabled, err := s.CheckEnabled(ctx)
	if err != nil || !enabled {
		return dto.UpdateInfo{}, err
	}
	res, err := s.d.Licensing.CheckUpdate(ctx, trigger)
	if err != nil {
		s.d.Updates.SetOffered(nil)
		return dto.UpdateInfo{}, checkError(err)
	}
	if err := s.d.Store.SetSetting(ctx, store.SettingLastChecked, strconv.FormatInt(s.d.Clock.Now().UnixMilli(), 10)); err != nil {
		s.log().Warn("最終確認日時の保存に失敗", "err", err)
	}
	if !res.Available || res.Latest == nil || !update.IsNewer(s.d.Version, res.Latest.Version) {
		s.d.Updates.SetOffered(nil)
		return dto.UpdateInfo{}, nil
	}
	rel := update.Release{Version: strings.TrimPrefix(res.Latest.Version, "v"), Update: *res.Latest}
	s.d.Updates.SetOffered(&rel)
	if trigger == licensing.TriggerManual {
		s.d.Updates.Unskip(rel.Version) // 利用者が確認したので、「あとで」にした版でも見せる
	}
	if auto, err := s.AutoEnabled(ctx); err != nil {
		s.log().Warn("自動アップデートの設定を読めません。先読みしません", "err", err)
	} else if auto && !s.d.Updates.IsSkipped(rel.Version) {
		s.d.Updates.PrepareAsync(rel)
	}
	return s.info(rel), nil
}

func (s *Service) info(rel update.Release) dto.UpdateInfo {
	return dto.UpdateInfo{Available: true, Version: rel.Version, CurrentVersion: s.d.Version, Notes: rel.Update.Notes, Size: rel.Update.Size}
}

// checkError は更新の確認の失敗を AppError にする。キーが無い（有効化していない）ときは、有効化を案内する。
func checkError(err error) error {
	switch {
	case errors.Is(err, licensing.ErrNotActivated):
		return apperr.Wrap(apperr.Validation, "ライセンスを有効にすると、更新を確認できます。", err)
	case errors.Is(err, context.Canceled):
		return apperr.Wrap(apperr.Cancelled, "キャンセルしました。", err)
	}
	return apperr.Wrap(apperr.Offline, "更新を確認できませんでした。", err)
}

// Offer は今知らせるべき新しい版（通信しない）。「あとで」にした版・更新を行わないビルドは {available:false}。
func (s *Service) Offer() dto.UpdateInfo {
	if s.d.Updates == nil {
		return dto.UpdateInfo{}
	}
	rel, ok := s.d.Updates.Offered()
	if !ok || s.d.Updates.IsSkipped(rel.Version) {
		return dto.UpdateInfo{}
	}
	return s.info(rel)
}

// StatusPayload は Manager の状態を画面へ伝える形にする。入れ替え待ち > ダウンロード中 > 失敗 > なし の順で段階を決める。
func StatusPayload(st update.State) events.UpdateStatusPayload {
	switch {
	case st.Staged != nil:
		p := events.UpdateStatusPayload{Stage: events.UpdateStageReady, Version: st.Staged.Version}
		if st.Failure != nil && st.Failure.Version == st.Staged.Version {
			p.Message = st.Failure.Message // 前回の入れ替えが完了しなかった、など
		}
		return p
	case st.Downloading != "":
		return events.UpdateStatusPayload{Stage: events.UpdateStageDownloading, Version: st.Downloading}
	case st.Failure != nil:
		return events.UpdateStatusPayload{Stage: events.UpdateStageFailed, Version: st.Failure.Version, Message: st.Failure.Message}
	}
	return events.UpdateStatusPayload{Stage: events.UpdateStageNone}
}

// Status は自動アップデートの現在の状態（ダウンロード中・入れ替え待ち・失敗・なし）を返す。
func (s *Service) Status() dto.UpdateStatus {
	if s.d.Updates == nil {
		return dto.UpdateStatus{Stage: events.UpdateStageNone}
	}
	return dto.UpdateStatus(StatusPayload(s.d.Updates.State()))
}
