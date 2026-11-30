package apptest

import "github.com/ousiassllc/nefos-inbox/internal/gmail"

// ListRecord は ListThreads の呼び出し記録。
type ListRecord struct {
	AccountID string
	Query     gmail.ListQuery
}
