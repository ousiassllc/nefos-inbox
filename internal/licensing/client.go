package licensing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	license "github.com/ousiassllc/license-go"
)

// Options は New の入力。
type Options struct {
	// EnvName は NEFOS_LICENSE_ENV の値。
	EnvName string
	// AppVersion は今の版（main.version。X.Y.Z だけが更新の対象。0.0.0 は開発ビルド）。
	AppVersion string
	Log        *slog.Logger

	// 以下はテスト用の差し替え。空なら環境から決める（本番のコードは渡さない）。
	BaseURL    string
	StorePath  string
	HTTPClient *http.Client
	Now        func() time.Time
	// LeaseKeys・UpdateKeys は kid → base64 の表（nil でない値で、環境の既定の表を置き換える）。
	LeaseKeys  map[string]string
	UpdateKeys map[string]string
}

// client は SDK を包んだ Client。
type client struct {
	c    *license.Client
	info Info
}

var _ Client = (*client)(nil)

// New は環境と鍵の表から SDK のクライアントを作る。基盤を使えないとき（環境の指定が誤り・本番のリース用の鍵が無い・鍵の表が壊れている）は
// 起動を止めず、状態がいつも unavailable の実装（NewDisabled）を返す。リース用の鍵はあるが更新用の鍵の表が空のときは、
// ライセンスは動かし、更新だけ止める（SDK の AppVersion を空にする）。
func New(o Options) Client {
	log := o.Log
	if log == nil {
		log = slog.Default()
	}
	env, ok := ParseEnv(o.EnvName)
	if !ok {
		log.Warn("NEFOS_LICENSE_ENV の値が正しくないため、ライセンスの確認を使えません")
		return NewDisabled(EnvProduction, o.AppVersion)
	}
	cfg := license.Config{
		Product: Product, BaseURL: baseURL(env), StorePath: o.StorePath, HTTPClient: o.HTTPClient, Now: o.Now,
		AppVersion: o.AppVersion,
	}
	if o.BaseURL != "" {
		cfg.BaseURL = o.BaseURL
	}
	leaseTable := o.LeaseKeys
	if leaseTable == nil && env == EnvStaging {
		leaseTable = stagingLeaseKeys
	}
	var err error
	if leaseTable != nil { // 本番は nil のまま（SDK の埋め込みの表を使う）
		if cfg.PublicKeys, err = decodeKeys(leaseTable); err != nil {
			log.Warn("リース用の公開鍵の表を読めないため、ライセンスの確認を使えません")
			return NewDisabled(env, o.AppVersion)
		}
	}
	updateTable := o.UpdateKeys
	if updateTable == nil {
		updateTable = updateKeyTable(env)
	}
	if cfg.UpdatePublicKeys, err = decodeKeys(updateTable); err != nil {
		log.Warn("更新用の公開鍵の表を読めないため、ライセンスの確認を使えません")
		return NewDisabled(env, o.AppVersion)
	}

	info := Info{Env: env, AppVersion: o.AppVersion, Usable: true, PortalURL: cfg.BaseURL + "/portal/login", PurchaseURL: purchaseURL}
	switch {
	case !IsReleaseVersion(o.AppVersion):
		// 開発ビルド（0.0.0）・nightly。SDK は AppVersion が X.Y.Z でなければ更新 API を呼ばない。0.0.0 は X.Y.Z なので、空にして更新を止める
		info.UpdateOff = UpdateOffNotRelease
		cfg.AppVersion = ""
	case len(cfg.UpdatePublicKeys) == 0:
		info.UpdateOff = UpdateOffNoKeys
		cfg.AppVersion = "" // 鍵が無いと SDK の New が失敗する。空にして更新だけ止める
	}
	c, err := license.New(cfg)
	if err != nil {
		// 本番のリース用の公開鍵がまだ無いとき（SDK の埋め込みの表が空）もここ。メッセージは鍵・URL を含まないが、型名だけ残す
		log.Warn("ライセンスの基盤を作れないため、ライセンスの確認を使えません", "err_type", fmt.Sprintf("%T", err))
		return NewDisabled(env, o.AppVersion)
	}
	return &client{c: c, info: info}
}

// Info は Client。
func (c *client) Info() Info { return c.info }

// State は Client。
func (c *client) State() State { return mapState(c.c.State()) }

// Check は Client。
func (c *client) Check(ctx context.Context) (State, error) {
	st, err := c.c.Check(ctx)
	return mapState(st), mapErr(err)
}

// Activate は Client。
func (c *client) Activate(ctx context.Context, key string) (State, error) {
	st, err := c.c.Activate(ctx, key)
	return mapState(st), mapErr(err)
}

// Deactivate は Client。
func (c *client) Deactivate(ctx context.Context) error { return mapErr(c.c.Deactivate(ctx)) }

// DeactivateDevice は Client。
func (c *client) DeactivateDevice(ctx context.Context, key, deviceID string) error {
	return mapErr(c.c.DeactivateDevice(ctx, key, deviceID))
}

// CheckUpdate は Client。
func (c *client) CheckUpdate(ctx context.Context, trigger UpdateTrigger) (UpdateCheck, error) {
	res, err := c.c.CheckUpdate(ctx, license.UpdateTrigger(trigger))
	if err != nil || !res.Available || res.Latest == nil {
		return UpdateCheck{}, mapErr(err)
	}
	l := res.Latest
	return UpdateCheck{Available: true, Latest: &Update{
		Version: l.Version, Tag: l.Tag, Notes: l.Notes, PublishedAt: l.PublishedAt, Filename: l.Filename,
		Size: l.Size, SHA256: l.SHA256, Signature: l.Signature, Kid: l.Kid,
	}}, nil
}

// DownloadUpdate は Client。
func (c *client) DownloadUpdate(ctx context.Context, u Update, dir string) (string, error) {
	path, err := c.c.DownloadUpdate(ctx, license.Update{
		Version: u.Version, Tag: u.Tag, Notes: u.Notes, PublishedAt: u.PublishedAt, Filename: u.Filename,
		Size: u.Size, SHA256: u.SHA256, Signature: u.Signature, Kid: u.Kid,
	}, dir)
	return path, mapErr(err)
}

// ReportUpdate は Client。
func (c *client) ReportUpdate(ctx context.Context, from, to string, result UpdateResult, detail string) error {
	return mapErr(c.c.ReportUpdate(ctx, from, to, license.UpdateResult(result), detail))
}

func mapState(s license.State) State {
	return State{
		Valid: s.Valid, Reason: Reason(s.Reason), InactiveReason: s.InactiveReason,
		Plan: s.Plan, PrioritySupport: s.PrioritySupport, MaxDevices: s.MaxDevices,
		Offline: s.Offline, LeaseExpiresAt: s.LeaseExpiresAt, Warning: s.Warning,
		MaskedKey: s.MaskedKey, LicenseeType: s.LicenseeType, OrganizationName: s.OrganizationName,
	}
}

// mapErr は SDK のエラーを domain/licensing のエラーにする（知らないエラー・通信の失敗はそのまま）。
func mapErr(err error) error {
	var (
		inactive *license.InactiveError
		limit    *license.DeviceLimitError
	)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, license.ErrInvalidKey):
		return ErrInvalidKey
	case errors.As(err, &inactive):
		return &InactiveError{Reason: inactive.Reason}
	case errors.Is(err, license.ErrInactive):
		return &InactiveError{}
	case errors.Is(err, license.ErrNotActivated):
		return ErrNotActivated
	case errors.Is(err, license.ErrUpdateVerify):
		return &verifyError{msg: err.Error()}
	case errors.As(err, &limit):
		devs := make([]Device, len(limit.Devices))
		for i, d := range limit.Devices {
			devs[i] = Device{ID: d.DeviceID, Label: d.DeviceLabel, LastSeenAt: d.LastSeenAt}
		}
		return &DeviceLimitError{Devices: devs}
	}
	return err
}

// verifyError は ErrUpdateVerify（errors.Is）で、SDK の理由（大きさ・ハッシュ・署名のどれか）を文に残す。
type verifyError struct{ msg string }

func (e *verifyError) Error() string        { return e.msg }
func (e *verifyError) Is(target error) bool { return target == ErrUpdateVerify }
