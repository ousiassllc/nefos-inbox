// Package licensing は ousiass-license（ライセンスの有効化・定期確認・自動アップデート）への接続。
// SDK（license-go）を包み、状態・更新の知らせ・エラーをこの製品の型で持つ（SDK の型はこのパッケージの外へ出さない）。
// 周期の実行・画面・入れ替えはここには無い（app/licensecore・app/updatecore・update が受け持つ）。
package licensing

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Product は ousiass-license の製品 ID。
const Product = "nefos-inbox"

// Reason は State.Reason。SDK の値に、基盤を使えないときの Unavailable を足したもの。
type Reason string

// Reason の値。
const (
	ReasonOK             Reason = "ok"
	ReasonNotActivated   Reason = "not_activated"
	ReasonInactive       Reason = "inactive"
	ReasonOfflineExpired Reason = "offline_expired"
	ReasonClockRollback  Reason = "clock_rollback"
	ReasonInvalidLease   Reason = "invalid_lease"
	// ReasonUnavailable はライセンス基盤を使えない（本番のリース用の鍵が無い・環境の指定の誤り・Android など）。
	ReasonUnavailable Reason = "unavailable"
)

// WarningPaymentPastDue は State.Warning の値（お支払いを確認できていない）。
const WarningPaymentPastDue = "payment_past_due"

// LicenseeOrganization は State.LicenseeType の値（席。ほかは個人）。
const LicenseeOrganization = "organization"

// State はライセンスの状態（キーそのものは持たない。MaskedKey だけ）。
type State struct {
	Valid  bool
	Reason Reason
	// InactiveReason は Reason が inactive のときの理由（canceled・unpaid など）。
	InactiveReason  string
	Plan            string
	PrioritySupport bool
	MaxDevices      int
	// Offline はサーバーに聞けず、保存してあるリースで判定したとき。
	Offline          bool
	LeaseExpiresAt   time.Time
	Warning          string
	MaskedKey        string
	LicenseeType     string
	OrganizationName string
}

// Env は接続先の環境。
type Env string

// Env の値。
const (
	EnvProduction Env = "production"
	EnvStaging    Env = "staging"
)

// UpdateOff は更新の確認を使えない理由。空なら使える。
type UpdateOff string

// UpdateOff の値。
const (
	UpdateOn UpdateOff = ""
	// UpdateOffNotRelease は正式版（X.Y.Z）ではない版（開発ビルド・nightly）。
	UpdateOffNotRelease UpdateOff = "not_release"
	// UpdateOffNoKeys は更新用の公開鍵がこのビルドに入っていない（鍵が無いと更新ファイルを検証できない）。
	UpdateOffNoKeys UpdateOff = "no_keys"
	// UpdateOffUnavailable はライセンス基盤そのものを使えない。
	UpdateOffUnavailable UpdateOff = "unavailable"
)

// Info は基盤の構成（通信しない）。
type Info struct {
	Env Env
	// AppVersion はこのアプリの版（X.Y.Z。開発ビルドは 0.0.0、nightly は X.Y.Z-nightly.YYYYMMDD）。
	AppVersion string
	// Usable は基盤を使えるか。false なら State は常に ReasonUnavailable。
	Usable    bool
	UpdateOff UpdateOff
	// PortalURL はマイページ（キーの再発行・支払い方法の更新）、PurchaseURL は購入の案内。外部ブラウザで開く。基盤を使えないときは空。
	PortalURL, PurchaseURL string
}

// Device はキーに登録された端末（台数の上限のときに解除する端末を選ばせる）。
type Device struct {
	ID         string
	Label      string
	LastSeenAt time.Time
}

// Update は新しい版の更新ファイル 1 つ（この OS・arch 向け）。
type Update struct {
	Version     string
	Tag         string
	Notes       string
	PublishedAt time.Time
	Filename    string
	Size        int64
	SHA256      string
	Signature   string
	Kid         string
}

// UpdateCheck は更新の確認の結果。Latest は Available のときだけ入る。
type UpdateCheck struct {
	Available bool
	Latest    *Update
}

// UpdateTrigger は更新の確認のきっかけ（サーバーの集計に使う）。
type UpdateTrigger string

// UpdateTrigger の値。
const (
	TriggerStartup  UpdateTrigger = "startup"
	TriggerManual   UpdateTrigger = "manual"
	TriggerPeriodic UpdateTrigger = "periodic"
)

// UpdateResult は更新の結果の報告。
type UpdateResult string

// UpdateResult の値。
const (
	UpdateSkipped       UpdateResult = "skipped"
	UpdateVerifyFailed  UpdateResult = "verify_failed"
	UpdateInstalled     UpdateResult = "installed"
	UpdateInstallFailed UpdateResult = "install_failed"
)

// エラー。SDK のエラーはアダプタがここに写す。
var (
	// ErrUnavailable はライセンス基盤を使えない（操作は何もせず断る）。
	ErrUnavailable = errors.New("licensing: unavailable")
	// ErrInvalidKey はキーが正しくない・この製品のキーではない。
	ErrInvalidKey = errors.New("licensing: invalid license key")
	// ErrInactive はライセンスが止まっている（理由は InactiveError）。
	ErrInactive = errors.New("licensing: inactive")
	// ErrNotActivated はこの端末が有効化されていない（キーが保存されていない）。
	ErrNotActivated = errors.New("licensing: device not activated")
	// ErrUpdateVerify は更新ファイルの大きさ・ハッシュ・署名が合わない。
	ErrUpdateVerify = errors.New("licensing: update verification failed")
)

// InactiveError は ErrInactive の理由つき。errors.Is(err, ErrInactive) が true。
type InactiveError struct{ Reason string }

func (e *InactiveError) Error() string { return fmt.Sprintf("%s (%s)", ErrInactive.Error(), e.Reason) }

// Is は ErrInactive と同じとみなす。
func (e *InactiveError) Is(target error) bool { return target == ErrInactive }

// DeviceLimitError は台数の上限。Devices はそのキーの登録済みの端末。
type DeviceLimitError struct{ Devices []Device }

func (e *DeviceLimitError) Error() string {
	return fmt.Sprintf("licensing: device limit reached (%d devices)", len(e.Devices))
}

var releaseVersionPattern = regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)

// DevVersion は -X main.version を注入しない開発ビルド・ローカルビルドの版（ルートの Taskfile.yml の VERSION の既定値と同じ）。
const DevVersion = "0.0.0"

// IsReleaseVersion は v が正式版の版（X.Y.Z。先頭の v は付けてもよい）か。開発ビルド（0.0.0）・nightly は false。
func IsReleaseVersion(v string) bool {
	return releaseVersionPattern.MatchString(v) && strings.TrimPrefix(v, "v") != DevVersion
}

// Client は ousiass-license との通信（SDK を包んだもの。基盤を使えないときは Disabled）。通信しない State・Info 以外は ctx を取る。
type Client interface {
	Info() Info
	// State は通信しない（保存済みのリースで判定。Offline は常に true になるので、サーバーに聞いた結果とは区別して扱う）。
	State() State
	// Check は保存済みのリースをサーバーに確かめる。通信できない・5xx・429 はエラーにせず保存済みのリースで State を返す。
	Check(ctx context.Context) (State, error)
	Activate(ctx context.Context, key string) (State, error)
	// Deactivate はこの端末の登録を解除する（保存したキー・リースを消す）。
	Deactivate(ctx context.Context) error
	// DeactivateDevice は入力中のキーで、別の端末の登録を解除する（台数の上限のとき）。
	DeactivateDevice(ctx context.Context, key, deviceID string) error
	CheckUpdate(ctx context.Context, trigger UpdateTrigger) (UpdateCheck, error)
	// DownloadUpdate は更新ファイルを dir に取得し、大きさ・ハッシュ・署名を確かめたファイルのパスを返す。合わなければ ErrUpdateVerify。
	DownloadUpdate(ctx context.Context, u Update, dir string) (string, error)
	ReportUpdate(ctx context.Context, from, to string, result UpdateResult, detail string) error
}
