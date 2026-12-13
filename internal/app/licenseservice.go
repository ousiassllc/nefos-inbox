package app

import (
	"context"

	"github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/app/licensecore"
)

// LicenseService はライセンスの有効化・解除・状態（ousiass-license。F-20）。Wails にバインドする。
// 利用は止めない（機能の制限はしない）: 状態を知らせ、キーの入力と解除ができるだけ。
type LicenseService struct {
	core *licensecore.Service
}

// NewLicenseService は LicenseService を作る。裏の確認（起動時と 24 時間ごと）は Start で始める。
func NewLicenseService(d *Deps) *LicenseService {
	return &LicenseService{core: licensecore.New((*deps.Deps)(d))}
}

// Start は起動時の確認と 24 時間ごとの確認を裏で始める（main が起動後に呼ぶ。ctx のキャンセルか Shutdown で止まる）。
func (s *LicenseService) Start(ctx context.Context) { s.core.Start(ctx) }

// Shutdown は裏の確認を止めて、終わるのを待つ。
func (s *LicenseService) Shutdown() { s.core.Shutdown() }

// GetLicenseStatus は今のライセンスの状態を返す（通信しない）。変わると license:status が発行される。
func (s *LicenseService) GetLicenseStatus(_ context.Context) (dto.LicenseStatus, error) {
	return s.core.Status(), nil
}

// ActivateLicense はキー（大文字小文字・ハイフン・空白は無視）で有効化する。失敗は LICENSE_INVALID_KEY・LICENSE_INACTIVE
// （details.inactiveReason）・LICENSE_DEVICE_LIMIT（details.devices。端末を選んで DeactivateLicenseDevice）・OFFLINE（通信できない）。
func (s *LicenseService) ActivateLicense(ctx context.Context, key string) (dto.LicenseStatus, error) {
	return s.core.Activate(ctx, key)
}

// DeactivateLicenseDevice は台数の上限のとき、入力中のキーで別の端末の登録を解除し、続けて有効化をやり直す。
// 解除すると、その端末で使っていたすべての製品の登録が消える。
func (s *LicenseService) DeactivateLicenseDevice(ctx context.Context, key, deviceID string) (dto.LicenseStatus, error) {
	return s.core.DeactivateDevice(ctx, key, deviceID)
}

// DeactivateLicense はこの端末の登録を解除する（保存したキー・リースを消す。画面で確認したあとに呼ぶ）。
func (s *LicenseService) DeactivateLicense(ctx context.Context) (dto.LicenseStatus, error) {
	return s.core.Deactivate(ctx)
}

// CheckLicense はサーバーに確かめて状態を更新する。通信できない・5xx・429 は保存済みのリースで判定する（エラーにしない）。
func (s *LicenseService) CheckLicense(ctx context.Context) (dto.LicenseStatus, error) {
	return s.core.Check(ctx)
}

// OpenLicensePortal はマイページ（キーの再発行・支払い方法の更新）を外部ブラウザで開く。
func (s *LicenseService) OpenLicensePortal(_ context.Context) error { return s.core.OpenPortal() }

// OpenLicensePurchase は購入の案内を外部ブラウザで開く。
func (s *LicenseService) OpenLicensePurchase(_ context.Context) error { return s.core.OpenPurchase() }
