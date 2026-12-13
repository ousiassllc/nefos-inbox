package licensecore

import (
	"context"
	"errors"
	"time"

	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

// 画面に出す文面（L-01 の表のとおり）。
const (
	msgInvalidKey  = "キーが正しくないか、この製品のキーではありません。"
	msgOffline     = "サーバーに接続できません。初回の有効化にはインターネット接続が必要です。"
	msgUnavailable = "このビルドではライセンスを確認できません。"
	msgNotActive   = "この端末はまだ有効化されていません。"
)

// mapError は基盤のエラーを AppError にする。キーの失敗（無効・停止・台数の上限）は専用のコード、それ以外（通信できない・5xx・429 を含む）は
// OFFLINE（保存済みのリースがあれば使い続けられる。有効化だけが失敗する）。キー・URL をメッセージに入れない。
func mapError(err error) error {
	var (
		inactive *licensing.InactiveError
		limit    *licensing.DeviceLimitError
	)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, licensing.ErrUnavailable):
		return apperr.Wrap(apperr.LicenseUnavailable, msgUnavailable, err)
	case errors.Is(err, licensing.ErrInvalidKey):
		return apperr.Wrap(apperr.LicenseInvalidKey, msgInvalidKey, err)
	case errors.As(err, &inactive):
		return apperr.Wrap(apperr.LicenseInactive, "ライセンスが止まっています。", err).WithDetail("inactiveReason", inactive.Reason)
	case errors.Is(err, licensing.ErrInactive):
		return apperr.Wrap(apperr.LicenseInactive, "ライセンスが止まっています。", err)
	case errors.Is(err, licensing.ErrNotActivated):
		return apperr.Wrap(apperr.Validation, msgNotActive, err)
	case errors.As(err, &limit):
		devices := make([]map[string]string, len(limit.Devices))
		for i, d := range limit.Devices {
			last := ""
			if !d.LastSeenAt.IsZero() {
				last = d.LastSeenAt.UTC().Format(time.RFC3339)
			}
			devices[i] = map[string]string{"id": d.ID, "label": d.Label, "lastSeenAt": last}
		}
		return apperr.Wrap(apperr.LicenseDeviceLimit, "このキーで使える台数がすべて使われています。", err).WithDetail("devices", devices)
	case errors.Is(err, context.Canceled):
		return apperr.Wrap(apperr.Cancelled, "キャンセルしました。", err)
	default:
		return apperr.Wrap(apperr.Offline, msgOffline, err)
	}
}
