// Package licensecore は ousiass-license のライセンスの有効化・解除・状態・定期確認（F-20）。
// 状態を覚え、変わるたびに license:status を発行する。利用は止めない: 確認の失敗はログに型名だけ残し、画面には出さない
// （通信できない・5xx・429 は保存済みのリースで使い続ける。明確な拒否だけが「停止」になる）。
// internal/app のファイル数・行数の上限のためサブパッケージにしている（updatecore と同じ）。
package licensecore

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/events"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

// CheckEvery はライセンスの定期確認の間隔（仮決め D-13。起動時＋ 24 時間ごと。周期の実行はアプリ側）。
const CheckEvery = 24 * time.Hour

// Service はライセンスの状態と操作。
type Service struct {
	d *deps.Deps

	mu sync.Mutex
	// state は最後に確かめた状態。SDK の State() は常に Offline になるので、サーバーに聞いた結果だけを Offline の表示に使う。
	state licensing.State
	// starting は起動時の確認が終わるまで true（Status.Checking）。
	starting bool

	startOnce sync.Once
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

// New は Service を作る（裏の確認は Start で始める）。
func New(d *deps.Deps) *Service {
	s := &Service{d: d}
	if c := s.client(); c != nil {
		s.state = c.State()
		s.state.Offline = false // まだサーバーに聞いていない
	}
	return s
}

func (s *Service) client() licensing.Client {
	if s.d.Licensing == nil || !s.d.Capabilities.SupportsLicense {
		return licensing.NewDisabled(licensing.EnvProduction, s.d.Version)
	}
	return s.d.Licensing
}

func (s *Service) log() *slog.Logger {
	if s.d.Logger != nil {
		return s.d.Logger
	}
	return slog.Default()
}

// Status は今の状態（通信しない）。
func (s *Service) Status() dto.LicenseStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.statusLocked()
}

func (s *Service) statusLocked() dto.LicenseStatus {
	info := s.client().Info()
	st := s.state
	out := dto.LicenseStatus{
		Usable: info.Usable, Env: string(info.Env), AppVersion: info.AppVersion,
		Reason: string(st.Reason), Valid: st.Valid, InactiveReason: st.InactiveReason,
		Plan: st.Plan, PrioritySupport: st.PrioritySupport, MaxDevices: st.MaxDevices,
		Offline: st.Offline, Warning: st.Warning, MaskedKey: st.MaskedKey,
		Seat: st.LicenseeType == licensing.LicenseeOrganization, OrganizationName: st.OrganizationName,
		Checking: s.starting, UpdateOff: string(info.UpdateOff),
	}
	if !st.LeaseExpiresAt.IsZero() {
		out.LeaseExpiresAt = st.LeaseExpiresAt.UTC().Format(time.RFC3339)
	}
	return out
}

// set は状態を覚えて、変わったことを画面へ知らせる。
func (s *Service) set(st licensing.State) {
	s.mu.Lock()
	s.state = st
	out := s.statusLocked()
	s.mu.Unlock()
	s.emit(out)
}

func (s *Service) emit(out dto.LicenseStatus) {
	if s.d.Events != nil {
		s.d.Events.Emit(events.LicenseStatus, out)
	}
}

// Activate はキーで有効化する（L-01）。失敗は mapError の AppError。
func (s *Service) Activate(ctx context.Context, key string) (dto.LicenseStatus, error) {
	st, err := s.client().Activate(ctx, key)
	if err != nil {
		return s.Status(), mapError(err)
	}
	s.set(st)
	return s.Status(), nil
}

// DeactivateDevice は入力中のキーで、別の端末の登録を解除して、有効化をやり直す（台数の上限。L-02）。
func (s *Service) DeactivateDevice(ctx context.Context, key, deviceID string) (dto.LicenseStatus, error) {
	if err := s.client().DeactivateDevice(ctx, key, deviceID); err != nil {
		return s.Status(), mapError(err)
	}
	return s.Activate(ctx, key)
}

// Deactivate はこの端末の登録を解除する（L-03。保存したキー・リースが消える）。
func (s *Service) Deactivate(ctx context.Context) (dto.LicenseStatus, error) {
	c := s.client()
	if err := c.Deactivate(ctx); err != nil {
		return s.Status(), mapError(err)
	}
	st := c.State()
	st.Offline = false
	s.set(st)
	return s.Status(), nil
}

// Check はサーバーに確かめて状態を覚える（L-03 の更新、起動時・定期の確認）。通信できない・5xx・429 は保存済みのリースで判定する。
func (s *Service) Check(ctx context.Context) (dto.LicenseStatus, error) {
	st, err := s.client().Check(ctx)
	if err != nil {
		return s.Status(), mapError(err)
	}
	s.set(st)
	return s.Status(), nil
}

// OpenPortal はマイページ（キーの再発行・支払い方法の更新）を外部ブラウザで開く。
func (s *Service) OpenPortal() error { return s.open(s.client().Info().PortalURL) }

// OpenPurchase は購入の案内を外部ブラウザで開く。
func (s *Service) OpenPurchase() error { return s.open(s.client().Info().PurchaseURL) }

func (s *Service) open(url string) error {
	if url == "" {
		return apperr.New(apperr.LicenseUnavailable, "このビルドではライセンスを確認できません。")
	}
	if s.d.Browser == nil {
		return apperr.New(apperr.Unsupported, "この端末ではブラウザを開けません。")
	}
	if err := s.d.Browser.Open(url); err != nil {
		return apperr.New(apperr.Internal, "ブラウザを開けませんでした。")
	}
	return nil
}

// Start は起動時の確認と、24 時間ごとの確認を裏で始める。ctx か Shutdown で止まる。基盤を使えないときは何もしない。
func (s *Service) Start(ctx context.Context) {
	s.startOnce.Do(func() {
		if !s.client().Info().Usable {
			return
		}
		ctx, s.cancel = context.WithCancel(ctx)
		s.mu.Lock()
		s.starting = true
		s.mu.Unlock()
		tick, stop := s.ticker()
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer stop()
			s.run(ctx, tick)
		}()
	})
}

func (s *Service) ticker() (<-chan time.Time, func()) {
	if s.d.LicenseTicker != nil {
		return s.d.LicenseTicker()
	}
	t := time.NewTicker(CheckEvery)
	return t.C, t.Stop
}

// Shutdown は裏の確認を止めて、終わるのを待つ（アプリの終了時）。
func (s *Service) Shutdown() {
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
}

func (s *Service) run(ctx context.Context, tick <-chan time.Time) {
	defer func() {
		if r := recover(); r != nil {
			s.log().Error("license check panicked", "panic", fmt.Sprint(r))
		}
	}()
	s.runCheck(ctx)
	s.mu.Lock()
	s.starting = false
	out := s.statusLocked()
	s.mu.Unlock()
	s.emit(out)
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick:
			s.runCheck(ctx)
		}
	}
}

// runCheck は失敗しても利用を止めない（ログに型名だけ残す）。
func (s *Service) runCheck(ctx context.Context) {
	if _, err := s.Check(ctx); err != nil && ctx.Err() == nil {
		s.log().Warn("ライセンスの確認に失敗しました", "err_type", fmt.Sprintf("%T", errors.Unwrap(err)))
	}
}
