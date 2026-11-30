package apptests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/app/apptest"
	"github.com/ousiassllc/nefos-inbox/internal/app/dto"
)

// 迷惑メールの一覧: 全アカウントの SPAM のスレッドを includeSpamTrash つきで引き、受信箱などは含めない。
func TestSearchInSpamListsSpamThreadsAcrossAccounts(t *testing.T) {
	svc, e := newInboxSvc(t)
	a := e.AddAccount(t, "a@x.example")
	b := e.AddAccount(t, "b@x.example")
	e.PutRemoteThread(a.ID, "a-spam", apptest.Msg("m1", "a-spam", at(1), "SPAM", "UNREAD"))
	e.PutRemoteThread(a.ID, "a-inbox", apptest.Msg("m2", "a-inbox", at(2), "INBOX"))
	e.PutRemoteThread(b.ID, "b-spam", apptest.Msg("m3", "b-spam", at(3), "SPAM"))
	ctx := t.Context()

	p, err := svc.Search(ctx, dto.SearchQuery{InSpam: true, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, []string{"b-spam", "a-spam"}, threadIDs(p.Items))
	assert.False(t, p.Items[0].InInbox)
	for _, r := range e.Gmail.ListQueries {
		assert.Equal(t, []string{"SPAM"}, r.Query.LabelIDs)
		assert.True(t, r.Query.IncludeSpamTrash, "includeSpamTrash を立てないと Gmail は迷惑メールを返さない")
	}
	assert.Len(t, e.Gmail.ListQueries, 2, "アカウントごとに 1 回")

	// アカウントの絞り込み（他の場所と同じ）
	p, err = svc.Search(ctx, dto.SearchQuery{InSpam: true, AccountIDs: []string{a.ID}, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, []string{"a-spam"}, threadIDs(p.Items))
	last := e.Gmail.ListQueries[len(e.Gmail.ListQueries)-1]
	assert.Equal(t, a.ID, last.AccountID)
}

// 通常の検索・クエリ空の検索は従来どおり（迷惑メールは引かない／空は VALIDATION）。
func TestSearchWithoutInSpamExcludesSpamAndRequiresQuery(t *testing.T) {
	svc, e := newInboxSvc(t)
	a := e.AddAccount(t, "a@x.example")
	e.PutRemoteThread(a.ID, "spam1", apptest.Msg("m1", "spam1", at(1), "SPAM"))
	e.PutRemoteThread(a.ID, "ok1", apptest.Msg("m2", "ok1", at(2), "INBOX"))

	p, err := svc.Search(t.Context(), dto.SearchQuery{Q: "subject", Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, []string{"ok1"}, threadIDs(p.Items))
	assert.False(t, e.Gmail.ListQueries[0].Query.IncludeSpamTrash)

	_, err = svc.Search(t.Context(), dto.SearchQuery{Limit: 10})
	_ = requireCode(t, "VALIDATION", err)
}

// 報告: そのアカウントで SPAM を付け INBOX を外す。別アカウントの同じ ID のスレッドには触らない。
func TestReportSpamMovesThreadToSpamOnOwningAccountOnly(t *testing.T) {
	svc, e := newInboxSvc(t)
	a := e.AddAccount(t, "a@x.example")
	b := e.AddAccount(t, "b@x.example")
	e.PutThread(t, a.ID, "t1", apptest.Msg("m1", "t1", at(1), "INBOX", "UNREAD"))
	e.PutThread(t, b.ID, "t1", apptest.Msg("m1", "t1", at(1), "INBOX"))
	ctx := t.Context()

	out, err := svc.ReportSpam(ctx, []dto.ThreadRef{ref(a.ID, "t1")})
	require.NoError(t, err)
	require.Len(t, out, 1)
	assert.False(t, out[0].InInbox)
	assert.Equal(t, []apptest.ModifyRecord{{AccountID: a.ID, ThreadID: "t1", Add: []string{"SPAM"}, Remove: []string{"INBOX"}}}, e.Gmail.Modified)
	assert.Empty(t, e.Gmail.Trashed, "完全削除・ゴミ箱はしない")
	rowB, err := e.Store.GetThread(ctx, b.ID, "t1")
	require.NoError(t, err)
	assert.True(t, rowB.InInbox, "別アカウントの同じ ID のスレッドは受信箱のまま")
}

// 「迷惑メールではない」: SPAM を外して INBOX を付ける。報告の取り消し（backToInbox=false）は INBOX を付けない。
func TestNotSpamRestoresInbox(t *testing.T) {
	svc, e := newInboxSvc(t)
	a := e.AddAccount(t, "a@x.example")
	e.PutThread(t, a.ID, "t1", apptest.Msg("m1", "t1", at(1), "SPAM"))
	e.PutThread(t, a.ID, "t2", apptest.Msg("m2", "t2", at(2), "SPAM"))
	ctx := t.Context()

	out, err := svc.NotSpam(ctx, []dto.ThreadRef{ref(a.ID, "t1")}, true)
	require.NoError(t, err)
	require.Len(t, out, 1)
	assert.True(t, out[0].InInbox)
	row, err := e.Store.GetThread(ctx, a.ID, "t1")
	require.NoError(t, err)
	assert.True(t, row.InInbox, "DB も受信箱に戻る")
	assert.Equal(t, apptest.ModifyRecord{AccountID: a.ID, ThreadID: "t1", Add: []string{"INBOX"}, Remove: []string{"SPAM"}}, e.Gmail.Modified[0])

	out, err = svc.NotSpam(ctx, []dto.ThreadRef{ref(a.ID, "t2")}, false)
	require.NoError(t, err)
	assert.False(t, out[0].InInbox)
	assert.Equal(t, apptest.ModifyRecord{AccountID: a.ID, ThreadID: "t2", Remove: []string{"SPAM"}}, e.Gmail.Modified[1])
}

// スレッド詳細は SPAM ラベルのスレッドで InSpam を立てる（画面が返信・AI 下書きを出さない根拠）。
func TestGetThreadMarksSpam(t *testing.T) {
	svc, e := newThreadSvc(t)
	a := e.AddAccount(t, "me@a.example")
	e.PutThread(t, a.ID, "spam", apptest.Msg("m1", "spam", at(1), "SPAM"))
	e.PutThread(t, a.ID, "ok", apptest.Msg("m2", "ok", at(2), "INBOX"))

	d, err := svc.GetThread(t.Context(), ref(a.ID, "spam"))
	require.NoError(t, err)
	assert.True(t, d.InSpam)
	d, err = svc.GetThread(t.Context(), ref(a.ID, "ok"))
	require.NoError(t, err)
	assert.False(t, d.InSpam)
}
