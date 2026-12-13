package licensecore_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/app"
	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/app/apptest"
	"github.com/ousiassllc/nefos-inbox/internal/capability"
	"github.com/ousiassllc/nefos-inbox/internal/events"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

func newService(t *testing.T) (*app.LicenseService, *apptest.Env) {
	t.Helper()
	e := apptest.NewEnv(t)
	e.Licensing.StateVal = licensing.State{Reason: licensing.ReasonNotActivated}
	return app.NewLicenseService(e.Deps), e
}

func errCode(t *testing.T, err error) *apperr.Error {
	t.Helper()
	var ae *apperr.Error
	require.True(t, errors.As(err, &ae), "apperr.Error ではない: %v", err)
	return ae
}

func TestActivateStoresStateAndNotifies(t *testing.T) {
	svc, e := newService(t)
	ctx := t.Context()

	got, err := svc.ActivateLicense(ctx, "ABCD-EFGH")
	require.NoError(t, err)
	assert.True(t, got.Valid)
	assert.Equal(t, "ok", got.Reason)
	assert.Equal(t, "NEFO-****-****-ABCD", got.MaskedKey)
	assert.Equal(t, []string{"ABCD-EFGH"}, e.Licensing.Activated)

	st, _ := svc.GetLicenseStatus(ctx)
	assert.True(t, st.Valid, "状態を覚える")
	require.Len(t, e.Events.Named(events.LicenseStatus), 1)
}

// L-01 の失敗の表示。キーそのものをメッセージ・詳細に入れない。
func TestActivateFailures(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		code string
	}{
		{"キーが正しくない", licensing.ErrInvalidKey, apperr.LicenseInvalidKey},
		{"停止している", &licensing.InactiveError{Reason: "canceled"}, apperr.LicenseInactive},
		{"通信できない（初回の有効化はオンライン必須）", errors.New("dial tcp: i/o timeout"), apperr.Offline},
		{"基盤を使えない", licensing.ErrUnavailable, apperr.LicenseUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, e := newService(t)
			e.Licensing.ActivateErr = tc.err
			_, err := svc.ActivateLicense(t.Context(), "SECRET-KEY-VALUE")
			ae := errCode(t, err)
			assert.Equal(t, tc.code, ae.Code)
			assert.NotContains(t, ae.Message, "SECRET-KEY-VALUE")
			assert.Empty(t, e.Events.Named(events.LicenseStatus), "失敗では状態を変えない")
		})
	}
}

func TestActivateInactiveCarriesReason(t *testing.T) {
	svc, e := newService(t)
	e.Licensing.ActivateErr = &licensing.InactiveError{Reason: "unpaid"}
	_, err := svc.ActivateLicense(t.Context(), "K")
	assert.Equal(t, "unpaid", errCode(t, err).Details["inactiveReason"])
}

// L-02: 台数の上限では端末の一覧を返し、選んだ端末を解除して自動で有効化し直す。
func TestDeviceLimitThenDeactivateDevice(t *testing.T) {
	svc, e := newService(t)
	seen := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	e.Licensing.ActivateErr = &licensing.DeviceLimitError{Devices: []licensing.Device{{ID: "dev-1", Label: "古い PC", LastSeenAt: seen}}}
	_, err := svc.ActivateLicense(t.Context(), "KEY")
	ae := errCode(t, err)
	require.Equal(t, apperr.LicenseDeviceLimit, ae.Code)
	devices, ok := ae.Details["devices"].([]map[string]string)
	require.True(t, ok)
	assert.Equal(t, []map[string]string{{"id": "dev-1", "label": "古い PC", "lastSeenAt": "2026-12-01T09:00:00Z"}}, devices)

	e.Licensing.ActivateErr = nil // 解除で空いた
	got, err := svc.DeactivateLicenseDevice(t.Context(), "KEY", "dev-1")
	require.NoError(t, err)
	assert.True(t, got.Valid)
	assert.Equal(t, []string{"dev-1"}, e.Licensing.DeviceDropped)
	assert.Equal(t, []string{"KEY", "KEY"}, e.Licensing.Activated, "解除のあとで有効化をやり直す")
}

func TestDeactivateClearsState(t *testing.T) {
	svc, e := newService(t)
	_, err := svc.ActivateLicense(t.Context(), "KEY")
	require.NoError(t, err)

	got, err := svc.DeactivateLicense(t.Context())
	require.NoError(t, err)
	assert.False(t, got.Valid)
	assert.Equal(t, "not_activated", got.Reason)
	assert.Equal(t, 1, e.Licensing.Deactivated)
}

// 通信できない・5xx・429 は SDK が保存済みのリースで状態を返す（エラーにしない）。明確な拒否は停止の状態になる。
func TestCheckKeepsUsingLeaseWhenOfflineAndStopsOnRefusal(t *testing.T) {
	svc, e := newService(t)
	e.Licensing.CheckState = licensing.State{Valid: true, Reason: licensing.ReasonOK, Offline: true, LeaseExpiresAt: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)}
	got, err := svc.CheckLicense(t.Context())
	require.NoError(t, err)
	assert.True(t, got.Valid)
	assert.True(t, got.Offline)
	assert.Equal(t, "2026-12-20T00:00:00Z", got.LeaseExpiresAt)

	e.Licensing.CheckState = licensing.State{Reason: licensing.ReasonInactive, InactiveReason: "canceled"}
	got, err = svc.CheckLicense(t.Context())
	require.NoError(t, err)
	assert.False(t, got.Valid)
	assert.Equal(t, "inactive", got.Reason)
	assert.Equal(t, "canceled", got.InactiveReason)
}

func TestStatusSeatAndWarning(t *testing.T) {
	svc, e := newService(t)
	e.Licensing.ActivateState = licensing.State{
		Valid: true, Reason: licensing.ReasonOK, Warning: licensing.WarningPaymentPastDue, PrioritySupport: true,
		LicenseeType: licensing.LicenseeOrganization, OrganizationName: "Ousiass",
	}
	got, err := svc.ActivateLicense(t.Context(), "K")
	require.NoError(t, err)
	assert.True(t, got.Seat)
	assert.Equal(t, "Ousiass", got.OrganizationName)
	assert.Equal(t, "payment_past_due", got.Warning)
	assert.True(t, got.PrioritySupport)
}

// 初期の状態は、まだサーバーに聞いていないので Offline にしない（SDK の State は常に Offline）。
func TestInitialStateIsNotOffline(t *testing.T) {
	e := apptest.NewEnv(t)
	st := app.NewLicenseService(e.Deps)
	got, _ := st.GetLicenseStatus(t.Context())
	assert.True(t, got.Valid)
	assert.False(t, got.Offline)
}

func TestPortalAndPurchaseOpenExternalBrowser(t *testing.T) {
	svc, e := newService(t)
	require.NoError(t, svc.OpenLicensePortal(t.Context()))
	require.NoError(t, svc.OpenLicensePurchase(t.Context()))
	assert.Equal(t, []string{"https://license.example/portal/login", "https://example.com/"}, e.Browser.URLs)
}

// Android（ライセンスを持たない）と基盤を使えないビルドでは、状態は unavailable で、操作は断る。通信しない。
func TestUnavailable(t *testing.T) {
	e := apptest.NewEnv(t)
	e.Deps.Capabilities = capability.Android()
	svc := app.NewLicenseService(e.Deps)
	got, _ := svc.GetLicenseStatus(t.Context())
	assert.False(t, got.Usable)
	assert.Equal(t, "unavailable", got.Reason)
	_, err := svc.ActivateLicense(t.Context(), "K")
	assert.Equal(t, apperr.LicenseUnavailable, errCode(t, err).Code)
	assert.Empty(t, e.Licensing.Activated)
	assert.Equal(t, apperr.LicenseUnavailable, errCode(t, svc.OpenLicensePortal(t.Context())).Code)
}

// 起動時と周期に確認する。基盤を使えないときは何もしない。確認の失敗でも止まらない。
func TestStartChecksAtLaunchAndEveryTick(t *testing.T) {
	e := apptest.NewEnv(t)
	tick := make(chan time.Time)
	e.Deps.LicenseTicker = func() (<-chan time.Time, func()) { return tick, func() {} }
	svc := app.NewLicenseService(e.Deps)
	svc.Start(t.Context())
	t.Cleanup(svc.Shutdown)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	// 起動時の確認が終わると checking=false の状態が発行される。
	require.GreaterOrEqual(t, len(e.Events.Wait(ctx, events.LicenseStatus, 2)), 2)
	got, _ := svc.GetLicenseStatus(t.Context())
	assert.False(t, got.Checking)

	// 失敗しても止まらず、次の周期でまた確認する。tick は受け取られた時点で、前の確認が終わっている。
	valid := e.Licensing.CheckState
	e.Licensing.SetCheck(licensing.State{}, errors.New("503"))
	tick <- time.Now()
	tick <- time.Now()
	assert.GreaterOrEqual(t, e.Licensing.CheckCount(), 2)
	e.Licensing.SetCheck(valid, nil)
	tick <- time.Now()
	require.Eventually(t, func() bool { return len(e.Events.Named(events.LicenseStatus)) >= 3 }, 5*time.Second, 10*time.Millisecond)
}

func TestStartDoesNothingWhenUnavailable(t *testing.T) {
	e := apptest.NewEnv(t)
	e.Deps.Capabilities = capability.Android()
	svc := app.NewLicenseService(e.Deps)
	svc.Start(t.Context())
	svc.Shutdown()
	assert.Zero(t, e.Licensing.CheckCount())
}
