package licensing

import "context"

// disabled は基盤を使えないときの Client（ネットワークに出ない。状態はいつも unavailable で、操作は ErrUnavailable で断る）。
// Android・テスト・本番のリース用の鍵がまだ無いビルド・環境の指定の誤りで使う。利用は止めない。
type disabled struct{ info Info }

var _ Client = disabled{}

// NewDisabled は基盤を使えない Client。appVersion は画面に出す今の版。
func NewDisabled(env Env, appVersion string) Client {
	return disabled{info: Info{Env: env, AppVersion: appVersion, UpdateOff: UpdateOffUnavailable}}
}

func (d disabled) Info() Info   { return d.info }
func (d disabled) State() State { return State{Reason: ReasonUnavailable} }

func (d disabled) Check(context.Context) (State, error) { return d.State(), ErrUnavailable }

func (d disabled) Activate(context.Context, string) (State, error) { return d.State(), ErrUnavailable }

func (disabled) Deactivate(context.Context) error { return ErrUnavailable }

func (disabled) DeactivateDevice(context.Context, string, string) error { return ErrUnavailable }

func (disabled) CheckUpdate(context.Context, UpdateTrigger) (UpdateCheck, error) {
	return UpdateCheck{}, ErrUnavailable
}

func (disabled) DownloadUpdate(context.Context, Update, string) (string, error) {
	return "", ErrUnavailable
}

func (disabled) ReportUpdate(context.Context, string, string, UpdateResult, string) error {
	return ErrUnavailable
}
