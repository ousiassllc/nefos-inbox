package composetests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/app"
	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/app/apptest"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
	"github.com/ousiassllc/nefos-inbox/internal/gmail"
	"github.com/ousiassllc/nefos-inbox/internal/logging"
	"github.com/ousiassllc/nefos-inbox/internal/store"
	syncer "github.com/ousiassllc/nefos-inbox/internal/sync"
)

// 作成・下書きの Gmail 呼び出しの認証切れでも、スレッドを開くときと同じく、アカウントを要再接続にして理由と契機をログに残す（#509）。
// invalid_grant は同期周期の経路と同じ状態メッセージにする。
func TestComposeNeedsReauthMarksAccount(t *testing.T) {
	draftContent := dto.ComposeContent{Subject: "s", BodyHTML: "<p>b</p>"}
	for _, op := range []struct {
		name string
		call func(t *testing.T, svc *app.ComposeService, e *apptest.Env, accountID string) error
		key  string
	}{
		{"SaveDraft", func(t *testing.T, svc *app.ComposeService, _ *apptest.Env, accountID string) error {
			s, err := svc.OpenCompose(t.Context(), dto.OpenComposeRequest{Mode: "new", AccountID: accountID})
			require.NoError(t, err)
			_, err = svc.SaveDraft(t.Context(), s.SessionID, draftContent)
			return err
		}, "CreateDraft"},
		{"DiscardDraft", func(t *testing.T, svc *app.ComposeService, _ *apptest.Env, accountID string) error {
			return svc.DiscardDraft(t.Context(), dto.DraftRef{AccountID: accountID, DraftID: "d1"})
		}, "DeleteDraft"},
		{"OpenCompose draft", func(t *testing.T, svc *app.ComposeService, _ *apptest.Env, accountID string) error {
			_, err := svc.OpenCompose(t.Context(), dto.OpenComposeRequest{Mode: "new", AccountID: accountID, DraftID: "d1"})
			return err
		}, "GetDraft"},
	} {
		for _, tc := range []struct {
			name, reason, wantMsg string
		}{
			{"invalid_grant", gmail.ReasonInvalidGrant, syncer.MsgTokenRevoked},
			{"api 401", gmail.ReasonAPIUnauthorized, "アカウントの接続が切れました。再接続してください。"},
		} {
			t.Run(op.name+"/"+tc.name, func(t *testing.T) {
				e := apptest.NewEnv(t)
				svc := app.NewComposeService(e.Deps)
				a := e.AddAccount(t, "me@a.example")
				var buf bytes.Buffer
				e.Deps.Logger = logging.NewWriter(&buf, slog.LevelInfo, logging.Meta{Version: "test"})
				e.Gmail.Err[op.key] = gmail.WithReason(fmt.Errorf("x: %w", gmail.ErrNeedsReauth), tc.reason)

				_ = requireCode(t, apperr.NeedsReauth, op.call(t, svc, e, a.ID))

				got, _ := e.Store.GetAccount(t.Context(), a.ID)
				assert.Equal(t, store.StatusNeedsReauth, got.Status)
				assert.Equal(t, tc.wantMsg, got.StatusMessage)
				line, _, found := bytes.Cut(buf.Bytes(), []byte{'\n'})
				require.True(t, found, "ログが出ていない")
				var rec map[string]any
				require.NoError(t, json.Unmarshal(line, &rec))
				assert.Equal(t, "account needs reauth", rec["msg"])
				assert.Equal(t, a.ID, rec["account"])
				assert.Equal(t, tc.reason, rec["reason"])
				assert.Equal(t, "action", rec["trigger"])
				assert.NotContains(t, buf.String(), "me@a.example")
			})
		}
	}
}

// 下書き一覧は、失敗したアカウントを Failures に入れるのに加えて、そのアカウントだけを要再接続にする。
func TestListDraftsNeedsReauthMarksFailedAccount(t *testing.T) {
	e := apptest.NewEnv(t)
	svc := app.NewComposeService(e.Deps)
	a := e.AddAccount(t, "me@a.example")
	b := e.AddAccount(t, "me@b.example")
	e.Gmail.Err["ListDrafts:"+a.ID] = gmail.WithReason(fmt.Errorf("x: %w", gmail.ErrNeedsReauth), gmail.ReasonInvalidGrant)

	got, err := svc.ListDrafts(t.Context(), nil)
	require.NoError(t, err)
	require.Len(t, got.Failures, 1)
	assert.Equal(t, a.ID, got.Failures[0].AccountID)
	assert.Equal(t, "NEEDS_REAUTH", got.Failures[0].Error["code"])

	ga, _ := e.Store.GetAccount(t.Context(), a.ID)
	assert.Equal(t, store.StatusNeedsReauth, ga.Status)
	assert.Equal(t, syncer.MsgTokenRevoked, ga.StatusMessage)
	gb, _ := e.Store.GetAccount(t.Context(), b.ID)
	assert.NotEqual(t, store.StatusNeedsReauth, gb.Status)
}
