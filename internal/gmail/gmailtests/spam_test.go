package gmailtests

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/gmail"
)

// 迷惑メールは includeSpamTrash を立てて SPAM ラベルで引く（立てないと Gmail は迷惑メールを返さない）。
func TestListThreadsIncludeSpamTrash(t *testing.T) {
	e := newTestEnv(t)
	e.f.HandleJSON("GET "+apiBase+"/threads", 200, map[string]any{"threads": []map[string]any{{"id": "s1"}}})

	_, err := e.c.ListThreads(context.Background(), testAccount, gmail.ListQuery{LabelIDs: []string{"SPAM"}, IncludeSpamTrash: true})
	require.NoError(t, err)
	_, err = e.c.ListThreads(context.Background(), testAccount, gmail.ListQuery{LabelIDs: []string{"INBOX"}})
	require.NoError(t, err)

	reqs := e.f.Requests("GET", apiBase+"/threads")
	require.Len(t, reqs, 2)
	assert.Equal(t, []string{"SPAM"}, reqs[0].Query["labelIds"])
	assert.Equal(t, "true", reqs[0].Query.Get("includeSpamTrash"))
	assert.Empty(t, reqs[1].Query.Get("includeSpamTrash"), "既定では迷惑メール・ゴミ箱を含めない")
}

// 迷惑メールの報告（SPAM を付け INBOX を外す）と「迷惑メールではない」（SPAM を外し INBOX を付ける）は threads.modify のラベル付け替え。
func TestModifyThreadSpamLabels(t *testing.T) {
	e := newTestEnv(t)
	e.f.HandleJSON("POST "+apiBase+"/threads/t1/modify", 200, map[string]any{"id": "t1"})

	require.NoError(t, e.c.ModifyThread(context.Background(), testAccount, "t1", []string{"SPAM"}, []string{"INBOX"}))
	require.NoError(t, e.c.ModifyThread(context.Background(), testAccount, "t1", []string{"INBOX"}, []string{"SPAM"}))

	reqs := e.f.Requests("POST", apiBase+"/threads/t1/modify")
	require.Len(t, reqs, 2)
	type body struct {
		Add    []string `json:"addLabelIds"`
		Remove []string `json:"removeLabelIds"`
	}
	var report, restore body
	require.NoError(t, json.Unmarshal(reqs[0].Body, &report))
	require.NoError(t, json.Unmarshal(reqs[1].Body, &restore))
	assert.Equal(t, body{Add: []string{"SPAM"}, Remove: []string{"INBOX"}}, report)
	assert.Equal(t, body{Add: []string{"INBOX"}, Remove: []string{"SPAM"}}, restore)
}
