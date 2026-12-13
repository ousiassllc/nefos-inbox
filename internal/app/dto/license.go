package dto

// LicenseStatus はライセンスの状態（キーそのものは持たない。MaskedKey だけ）。画面（設定の「ライセンス」・上部の帯）が使う。
type LicenseStatus struct {
	// Usable はライセンス基盤を使えるか。false（Android・本番のリース用の鍵が無いビルド・環境の指定の誤り）なら Reason は常に unavailable。
	Usable bool `json:"usable"`
	// Env は接続先の環境（production／staging）。
	Env        string `json:"env"`
	AppVersion string `json:"appVersion"`
	// Reason は ok／not_activated／inactive／offline_expired／clock_rollback／invalid_lease／unavailable。
	Reason string `json:"reason"`
	Valid  bool   `json:"valid"`
	// InactiveReason は Reason が inactive のときの理由（canceled・unpaid・incomplete・paused・revoked・unassigned・expired）。
	InactiveReason  string `json:"inactiveReason,omitempty"`
	Plan            string `json:"plan,omitempty"`
	PrioritySupport bool   `json:"prioritySupport"`
	MaxDevices      int    `json:"maxDevices,omitempty"`
	// Offline はサーバーに聞けず、保存してあるリースで判定したとき。
	Offline bool `json:"offline"`
	// LeaseExpiresAt はリースの期限（RFC 3339。オフラインで使える期限）。
	LeaseExpiresAt string `json:"leaseExpiresAt,omitempty"`
	// Warning は payment_past_due（お支払いを確認できていない）か空。
	Warning   string `json:"warning,omitempty"`
	MaskedKey string `json:"maskedKey,omitempty"`
	// Seat は組織の席のとき true（OrganizationName は組織名）。
	Seat             bool   `json:"seat"`
	OrganizationName string `json:"organizationName,omitempty"`
	// Checking は起動時の確認が終わっていない間 true（画面が「未確認」を警告にしないため）。
	Checking bool `json:"checking"`
	// UpdateOff は更新の確認を使えない理由（空なら使える。not_release＝開発ビルド・nightly／no_keys＝更新用の公開鍵が無いビルド／unavailable＝基盤を使えない）。
	UpdateOff string `json:"updateOff,omitempty"`
}

// LicenseDevice はキーに登録された端末（台数の上限のとき、解除する端末を選ばせる。L-02）。
type LicenseDevice struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	LastSeenAt string `json:"lastSeenAt,omitempty"`
}
