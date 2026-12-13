package apptests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/app"
	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/app/apptest"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/store"
)

func newAppSvc(t *testing.T) (*app.AppService, *apptest.Env) {
	t.Helper()
	e := apptest.NewEnv(t)
	return app.NewAppService(e.Deps), e
}

func TestInboxFilterRoundTripDropsUnknownAccounts(t *testing.T) {
	svc, e := newAppSvc(t)
	ctx := t.Context()
	f, err := svc.GetInboxFilter(ctx)
	require.NoError(t, err)
	assert.Equal(t, dto.InboxFilter{AccountIDs: []string{}}, f, "未保存は全アカウント・未読のみなし")

	a := e.AddAccount(t, "a@x.example")
	b := e.AddAccount(t, "b@x.example")
	require.NoError(t, svc.SetInboxFilter(ctx, dto.InboxFilter{AccountIDs: []string{a.ID, "ghost", a.ID}, UnreadOnly: true}))
	f, err = svc.GetInboxFilter(ctx)
	require.NoError(t, err)
	assert.Equal(t, dto.InboxFilter{AccountIDs: []string{a.ID}, UnreadOnly: true}, f)

	require.NoError(t, svc.SetInboxFilter(ctx, dto.InboxFilter{AccountIDs: []string{a.ID, b.ID}}))
	require.NoError(t, app.NewAccountService(e.Deps).RemoveAccount(ctx, a.ID))
	f, err = svc.GetInboxFilter(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{b.ID}, f.AccountIDs, "削除済みアカウントは取得時にも除く")
}

func TestInboxFilterCorruptValueFallsBack(t *testing.T) {
	svc, e := newAppSvc(t)
	require.NoError(t, e.Store.SetSetting(t.Context(), "inbox.filter", `"not an object"`))
	f, err := svc.GetInboxFilter(t.Context())
	require.NoError(t, err)
	assert.Equal(t, dto.InboxFilter{AccountIDs: []string{}}, f)
}

func TestAppInfoAndUpdateToggle(t *testing.T) {
	svc, e := newAppSvc(t)
	ctx := t.Context()
	info, err := svc.GetAppInfo(ctx)
	require.NoError(t, err)
	assert.Equal(t, dto.AppInfo{Version: "0.1.0", UpdateCheckEnabled: true, DataDir: e.Deps.DataDir, SendConfirmEnabled: true, NotifyScope: "primary"}, info)

	require.NoError(t, svc.SetUpdateCheckEnabled(ctx, false))
	info, _ = svc.GetAppInfo(ctx)
	assert.False(t, info.UpdateCheckEnabled)
	require.NoError(t, svc.SetUpdateCheckEnabled(ctx, true))
	info, _ = svc.GetAppInfo(ctx)
	assert.True(t, info.UpdateCheckEnabled)
}

func TestSendConfirmSetting(t *testing.T) {
	svc, e := newAppSvc(t)
	ctx := t.Context()
	info, err := svc.GetAppInfo(ctx)
	require.NoError(t, err)
	assert.True(t, info.SendConfirmEnabled, "既定は確認画面を出す")

	require.NoError(t, svc.SetSendConfirmEnabled(ctx, false))
	info, _ = svc.GetAppInfo(ctx)
	assert.False(t, info.SendConfirmEnabled)
	require.NoError(t, svc.SetSendConfirmEnabled(ctx, true))
	info, _ = svc.GetAppInfo(ctx)
	assert.True(t, info.SendConfirmEnabled)

	require.NoError(t, e.Store.SetSetting(ctx, store.SettingSendConfirm, `"garbage"`))
	info, _ = svc.GetAppInfo(ctx)
	assert.True(t, info.SendConfirmEnabled, "壊れた保存値は既定（オン）に戻す")
}

func TestNotifyScopeDefaultsToPrimaryAndRoundTrips(t *testing.T) {
	svc, e := newAppSvc(t)
	ctx := t.Context()
	info, err := svc.GetAppInfo(ctx)
	require.NoError(t, err)
	assert.Equal(t, "primary", info.NotifyScope, "保存値が無い（更新した利用者）ときはメインだけ")

	require.NoError(t, svc.SetNotifyScope(ctx, "all"))
	info, _ = svc.GetAppInfo(ctx)
	assert.Equal(t, "all", info.NotifyScope)
	require.NoError(t, svc.SetNotifyScope(ctx, "primary"))
	info, _ = svc.GetAppInfo(ctx)
	assert.Equal(t, "primary", info.NotifyScope)

	err = svc.SetNotifyScope(ctx, "everything")
	var ae *apperr.Error
	require.ErrorAs(t, err, &ae)
	assert.Equal(t, apperr.Validation, ae.Code)
	info, _ = svc.GetAppInfo(ctx)
	assert.Equal(t, "primary", info.NotifyScope, "未知の値は保存しない")

	require.NoError(t, e.Store.SetSetting(ctx, store.SettingNotifyScope, `"garbage"`))
	info, _ = svc.GetAppInfo(ctx)
	assert.Equal(t, "primary", info.NotifyScope, "壊れた保存値はメインだけに戻す")
}

func TestAckBeforeQuit(t *testing.T) {
	svc, e := newAppSvc(t)
	require.NoError(t, svc.AckBeforeQuit(t.Context()), "QuitAck が nil でも成功")
	n := 0
	e.Deps.QuitAck = func() { n++ }
	require.NoError(t, svc.AckBeforeQuit(t.Context()))
	require.NoError(t, svc.AckBeforeQuit(t.Context()))
	assert.Equal(t, 2, n)
}
