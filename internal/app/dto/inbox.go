package dto

// InboxQuery は受信箱の取得条件。AccountIDs が空ならすべて。Limit は 1〜100（既定 50）。
// Tab は受信箱のタブ（"" または "all"＝すべて、"primary"＝メイン、"social"＝ソーシャル、"promotions"＝プロモーション、
// "new"＝新着＝未読だけ）。それ以外は VALIDATION。
type InboxQuery struct {
	AccountIDs []string `json:"accountIds"`
	UnreadOnly bool     `json:"unreadOnly"`
	Tab        string   `json:"tab,omitempty"`
	Limit      int      `json:"limit"`
	Cursor     string   `json:"cursor,omitempty"`
}

// SearchQuery は Gmail 検索クエリ（そのまま渡す）。InSpam が true のときは迷惑メール（SPAM ラベル）のスレッドだけを引く
// （迷惑メールを見る場所用。Q は絞り込みの条件で、空でもよい）。
type SearchQuery struct {
	Q          string   `json:"q"`
	InSpam     bool     `json:"inSpam,omitempty"`
	AccountIDs []string `json:"accountIds"`
	Limit      int      `json:"limit"`
	Cursor     string   `json:"cursor,omitempty"`
}

// RefreshResult はアカウントごとの手動更新の結果。
type RefreshResult struct {
	AccountID string         `json:"accountId"`
	OK        bool           `json:"ok"`
	Error     map[string]any `json:"error,omitempty"`
}

// RefreshResponse は Refresh の戻り値。
type RefreshResponse struct {
	Results []RefreshResult `json:"results"`
}
