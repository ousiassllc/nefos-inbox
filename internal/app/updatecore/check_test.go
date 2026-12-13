package updatecore_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/app"
	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/app/apptest"
	appdeps "github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/app/updatecore"
	"github.com/ousiassllc/nefos-inbox/internal/capability"
	"github.com/ousiassllc/nefos-inbox/internal/events"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
	"github.com/ousiassllc/nefos-inbox/internal/store"
)

func TestCheckForUpdateOutcomes(t *testing.T) {
	a := newAutoUpdateEnv(t, "")
	ctx := t.Context()

	info, err := a.Svc.CheckForUpdate(ctx)
	require.NoError(t, err)
	assert.Equal(t, dto.UpdateInfo{}, info, "更新なし")

	a.Licensing.SetUpdate(licensing.UpdateCheck{Available: true, Latest: &licensing.Update{Version: "0.1.0"}}, nil)
	info, _ = a.Svc.CheckForUpdate(ctx)
	assert.False(t, info.Available, "同じ版は新版ではない（サーバーの update_available だけを信じない）")

	a.Licensing.SetUpdate(licensing.UpdateCheck{}, errors.New("503"))
	_, err = a.Svc.CheckForUpdate(ctx)
	requireCode(t, apperr.Offline, err)

	a.Licensing.SetUpdate(licensing.UpdateCheck{}, licensing.ErrNotActivated)
	_, err = a.Svc.CheckForUpdate(ctx)
	requireCode(t, apperr.Validation, err)
}

// 更新 API のエラーでは、ライセンスの状態には触れず、確認の失敗として扱う（利用は止めない）。
func TestUpdateErrorDoesNotTouchLicense(t *testing.T) {
	a := newAutoUpdateEnv(t, "")
	a.Licensing.SetUpdate(licensing.UpdateCheck{}, &licensing.InactiveError{Reason: "canceled"})
	_, err := a.Svc.CheckForUpdate(t.Context())
	requireCode(t, apperr.Offline, err)
	assert.Zero(t, a.Licensing.Deactivated)
	assert.Zero(t, a.Licensing.Checks, "ライセンスの確認（validate）は呼ばない")
}

func TestUpdateCheckDoesNotCallWhenNotApplicable(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*autoUpdateEnv)
	}{
		{"更新確認の設定がオフ", func(a *autoUpdateEnv) { require.NoError(t, a.Svc.SetUpdateCheckEnabled(t.Context(), false)) }},
		{"開発ビルド・nightly（更新の対象外）", func(a *autoUpdateEnv) { a.Licensing.InfoValue.UpdateOff = licensing.UpdateOffNotRelease }},
		{"更新用の公開鍵が無いビルド", func(a *autoUpdateEnv) { a.Licensing.InfoValue.UpdateOff = licensing.UpdateOffNoKeys }},
		{"更新を行わないビルド（Updates が nil）", func(a *autoUpdateEnv) { a.Deps.Updates = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newAutoUpdateEnv(t, "0.2.0")
			tc.setup(a)
			svc := app.NewAppService(a.Deps)

			info, err := svc.CheckForUpdate(t.Context())
			require.NoError(t, err)
			assert.Equal(t, dto.UpdateInfo{}, info)
			assert.Zero(t, a.Licensing.UpdateCheckCount(), "通信しない")
			assert.Empty(t, a.files(t))
		})
	}
}

// Android は ousiass-license の対象外で、更新確認の設定を持たない。
func TestUpdateCheckUnsupportedOnAndroid(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.2.0")
	a.Deps.Capabilities = capability.Android()
	a.Deps.Updates = nil
	svc := app.NewAppService(a.Deps)
	ctx := t.Context()

	info, err := svc.GetAppInfo(ctx)
	require.NoError(t, err)
	assert.False(t, info.UpdateCheckEnabled)
	assert.False(t, info.AutoUpdateSupported)
	requireCode(t, apperr.Unsupported, svc.SetUpdateCheckEnabled(ctx, true))
	got, err := svc.CheckForUpdate(ctx)
	require.NoError(t, err)
	assert.Equal(t, dto.UpdateInfo{}, got)
	assert.Zero(t, a.Licensing.UpdateCheckCount())
}

func TestAutoUpdateSettingRoundTripAndDiscard(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.2.0")
	ctx := t.Context()
	info, err := a.Svc.GetAppInfo(ctx)
	require.NoError(t, err)
	assert.True(t, info.AutoUpdateSupported)
	assert.True(t, info.AutoUpdateEnabled, "既定はオン")

	_, err = a.Svc.CheckForUpdate(ctx)
	require.NoError(t, err)
	a.waitStage(t, events.UpdateStageReady)

	require.NoError(t, a.Svc.SetAutoUpdateEnabled(ctx, false))
	info, _ = a.Svc.GetAppInfo(ctx)
	assert.False(t, info.AutoUpdateEnabled)
	assert.Empty(t, a.files(t), "オフにすると用意済みのファイルも捨てる")
	st, _ := a.Svc.GetUpdateStatus(ctx)
	assert.Equal(t, events.UpdateStageNone, st.Stage)
	offer, _ := a.Svc.GetUpdateOffer(ctx)
	assert.True(t, offer.Available, "新しい版の知らせは残る（「今すぐ更新」で入れられる）")

	require.NoError(t, a.Svc.SetAutoUpdateEnabled(ctx, true))
	raw, ok, err := a.Store.GetSetting(ctx, store.SettingAutoUpdate)
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "true", raw)
}

// 更新確認そのものをオフにすると、用意済みの更新も知らせも捨てる。
func TestUpdateCheckOffDiscardsStagedUpdate(t *testing.T) {
	a := newAutoUpdateEnv(t, "0.2.0")
	ctx := t.Context()
	_, err := a.Svc.CheckForUpdate(ctx)
	require.NoError(t, err)
	a.waitStage(t, events.UpdateStageReady)

	require.NoError(t, a.Svc.SetUpdateCheckEnabled(ctx, false))
	assert.Empty(t, a.files(t))
	offer, _ := a.Svc.GetUpdateOffer(ctx)
	assert.False(t, offer.Available)
	assert.False(t, a.applyOnExit(ctx))
}

func TestAutoUpdateUnsupportedBuild(t *testing.T) {
	e := apptest.NewEnv(t) // Updates が nil（Android・開発用の Linux・開発ビルド）
	svc := app.NewAppService(e.Deps)
	ctx := t.Context()
	info, err := svc.GetAppInfo(ctx)
	require.NoError(t, err)
	assert.False(t, info.AutoUpdateSupported)
	assert.False(t, info.AutoUpdateEnabled)
	requireCode(t, apperr.Unsupported, svc.SetAutoUpdateEnabled(ctx, true))
	requireCode(t, apperr.Unsupported, svc.RestartToUpdate(ctx))
	requireCode(t, apperr.Unsupported, svc.InstallUpdate(ctx))
	st, err := svc.GetUpdateStatus(ctx)
	require.NoError(t, err)
	assert.Equal(t, events.UpdateStageNone, st.Stage)
	assert.False(t, updatecore.New((*appdeps.Deps)(e.Deps)).ApplyOnExit(ctx))
}
