package app

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/app/composecore"
	"github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/app/updatecore"
	"github.com/ousiassllc/nefos-inbox/internal/store"
)

// AppService はアプリ設定（受信箱フィルタ等）・バージョン・更新確認（バインディング仕様 §7）。
type AppService struct {
	d       *Deps
	updates *updatecore.Service
}

// NewAppService は AppService を作る。
func NewAppService(d *Deps) *AppService {
	return &AppService{d: d, updates: updatecore.New((*deps.Deps)(d))}
}

// GetInboxFilter は保存済みフィルタを返す。存在しないアカウント ID は除く。
func (s *AppService) GetInboxFilter(ctx context.Context) (dto.InboxFilter, error) {
	filter := dto.InboxFilter{AccountIDs: []string{}}
	raw, ok, err := s.d.Store.GetSetting(ctx, store.SettingInboxFilter)
	if err != nil {
		return dto.InboxFilter{}, apperr.FromInfra(err, "")
	}
	if ok {
		if err := json.Unmarshal([]byte(raw), &filter); err != nil {
			// 壊れた保存値は既定に戻す（利用者操作で上書きされる）。
			logger(s.d).Warn("保存済みの受信箱フィルタを読めません。既定を使います", "err", err)
			filter = dto.InboxFilter{}
		}
	}
	_, byID, err := accountsByID(s.d, ctx)
	if err != nil {
		return dto.InboxFilter{}, err
	}
	ids := make([]string, 0, len(filter.AccountIDs))
	for _, id := range filter.AccountIDs {
		if _, ok := byID[id]; ok && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	filter.AccountIDs = ids
	return filter, nil
}

// SetInboxFilter はフィルタを保存する。存在しないアカウント ID は除いて保存する。
func (s *AppService) SetInboxFilter(ctx context.Context, filter dto.InboxFilter) error {
	_, byID, err := accountsByID(s.d, ctx)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(filter.AccountIDs))
	for _, id := range filter.AccountIDs {
		if _, ok := byID[id]; ok && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	b, err := json.Marshal(dto.InboxFilter{AccountIDs: ids, UnreadOnly: filter.UnreadOnly})
	if err != nil {
		return apperr.FromInfra(err, "")
	}
	if err := s.d.Store.SetSetting(ctx, store.SettingInboxFilter, string(b)); err != nil {
		return apperr.FromInfra(err, "")
	}
	return nil
}

// GetAppInfo はバージョン・更新確認と自動アップデートの有効／無効・データ保存先を返す。
func (s *AppService) GetAppInfo(ctx context.Context) (dto.AppInfo, error) {
	check, err := s.updates.CheckEnabled(ctx)
	if err != nil {
		return dto.AppInfo{}, err
	}
	auto, err := s.updates.AutoEnabled(ctx)
	if err != nil {
		return dto.AppInfo{}, err
	}
	confirm, err := composecore.SendConfirmEnabled(ctx, (*deps.Deps)(s.d))
	if err != nil {
		return dto.AppInfo{}, err
	}
	scope, err := store.LoadNotifyScope(ctx, s.d.Store)
	if err != nil {
		return dto.AppInfo{}, apperr.FromInfra(err, "")
	}
	return dto.AppInfo{
		Version: s.d.Version, UpdateCheckEnabled: check,
		AutoUpdateSupported: s.updates.Supported(), AutoUpdateEnabled: auto, DataDir: s.d.DataDir,
		SendConfirmEnabled: confirm, NotifyScope: string(scope),
	}, nil
}

// SetNotifyScope は新着通知の対象にするメール（"primary"＝メインだけ／"all"＝すべて）を保存する。全アカウント共通で、
// アカウントごとの通知のオン・オフはこれと別に効く（オフのアカウントは、どちらでも通知しない）。それ以外の値は VALIDATION（#395）。
func (s *AppService) SetNotifyScope(ctx context.Context, scope string) error {
	v := store.NotifyScope(scope)
	if !v.Valid() {
		return apperr.New(apperr.Validation, "通知するメールは「メインだけ」か「すべて」を選んでください。")
	}
	if err := store.SaveNotifyScope(ctx, s.d.Store, v); err != nil {
		return apperr.FromInfra(err, "")
	}
	return nil
}

// SetSendConfirmEnabled は送信前に確認画面を出すか（既定オン）を保存する。オフでも、送信元は受信したアカウントに
// 固定され、送信は PrepareSend の確認トークンを使った Send を人がボタンを押したときだけ行う（#313）。
func (s *AppService) SetSendConfirmEnabled(ctx context.Context, enabled bool) error {
	return composecore.SetSendConfirmEnabled(ctx, (*deps.Deps)(s.d), enabled)
}

// AckBeforeQuit は終了前の保存が済んだことをトレイの終了処理（platform.Quitter）へ知らせる。
// フロントは events.BeforeQuit を受けて未保存の下書きを保存してから呼ぶ（F-12）。
func (s *AppService) AckBeforeQuit(_ context.Context) error {
	if s.d.QuitAck != nil {
		s.d.QuitAck()
	}
	return nil
}
