package apptest

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

// ReportedUpdate は FakeLicensing に届いた更新の結果の報告。
type ReportedUpdate struct {
	From, To string
	Result   licensing.UpdateResult
	Detail   string
}

// FakeLicensing は licensing.Client のフェイク（ネットワークに出ない）。既定は、有効なライセンスで、更新が使える正式版。
type FakeLicensing struct {
	mu sync.Mutex

	InfoValue Info
	StateVal  licensing.State
	// ActivateState・ActivateErr は Activate の結果。CheckState・CheckErr は Check の結果。
	ActivateState licensing.State
	ActivateErr   error
	CheckState    licensing.State
	CheckErr      error
	DeactivateErr error
	// Update・UpdateErr は CheckUpdate の結果。
	Update    licensing.UpdateCheck
	UpdateErr error
	// DownloadBody は DownloadUpdate が dir に書くファイルの中身。DownloadErr があればそれを返す。
	DownloadBody []byte
	DownloadErr  error

	Checks         int
	UpdateChecks   int
	Triggers       []licensing.UpdateTrigger
	Activated      []string
	Deactivated    int
	DeviceDropped  []string
	Reports        []ReportedUpdate
	ReportErr      error
	DownloadedDirs []string
}

// Info は licensing.Info の別名（apptest の利用側が import を増やさないため）。
type Info = licensing.Info

var _ licensing.Client = (*FakeLicensing)(nil)

// NewFakeLicensing は既定のフェイクを返す。
func NewFakeLicensing() *FakeLicensing {
	valid := licensing.State{Valid: true, Reason: licensing.ReasonOK, Plan: "nefos-inbox-monthly", MaxDevices: 3, MaskedKey: "NEFO-****-****-ABCD"}
	return &FakeLicensing{
		InfoValue:     Info{Env: licensing.EnvStaging, AppVersion: "0.1.0", Usable: true, PortalURL: "https://license.example/portal/login", PurchaseURL: "https://example.com/"},
		StateVal:      valid,
		ActivateState: valid, CheckState: valid,
		DownloadBody: []byte("fake update file"),
	}
}

// Info は licensing.Client。
func (f *FakeLicensing) Info() Info {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.InfoValue
}

// State は licensing.Client。
func (f *FakeLicensing) State() licensing.State {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := f.StateVal
	st.Offline = true // SDK と同じく、通信なしの State は常に Offline
	return st
}

// Check は licensing.Client。
func (f *FakeLicensing) Check(context.Context) (licensing.State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Checks++
	return f.CheckState, f.CheckErr
}

// Activate は licensing.Client。
func (f *FakeLicensing) Activate(_ context.Context, key string) (licensing.State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Activated = append(f.Activated, key)
	if f.ActivateErr == nil {
		f.StateVal = f.ActivateState
	}
	return f.ActivateState, f.ActivateErr
}

// Deactivate は licensing.Client。
func (f *FakeLicensing) Deactivate(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.DeactivateErr != nil {
		return f.DeactivateErr
	}
	f.Deactivated++
	f.StateVal = licensing.State{Reason: licensing.ReasonNotActivated}
	return nil
}

// DeactivateDevice は licensing.Client。
func (f *FakeLicensing) DeactivateDevice(_ context.Context, _, deviceID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.DeviceDropped = append(f.DeviceDropped, deviceID)
	return f.DeactivateErr
}

// CheckUpdate は licensing.Client。
func (f *FakeLicensing) CheckUpdate(_ context.Context, trigger licensing.UpdateTrigger) (licensing.UpdateCheck, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.UpdateChecks++
	f.Triggers = append(f.Triggers, trigger)
	return f.Update, f.UpdateErr
}

// DownloadUpdate は licensing.Client。dir に u.Filename を書く（実際の検証はしない。検証の失敗は DownloadErr で作る）。
func (f *FakeLicensing) DownloadUpdate(_ context.Context, u licensing.Update, dir string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.DownloadedDirs = append(f.DownloadedDirs, dir)
	if f.DownloadErr != nil {
		return "", f.DownloadErr
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := u.Filename
	if name == "" {
		name = "update-" + u.Version + ".bin"
	}
	path := filepath.Join(dir, name)
	return path, os.WriteFile(path, f.DownloadBody, 0o600)
}

// ReportUpdate は licensing.Client。
func (f *FakeLicensing) ReportUpdate(_ context.Context, from, to string, result licensing.UpdateResult, detail string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ReportErr != nil {
		return f.ReportErr
	}
	f.Reports = append(f.Reports, ReportedUpdate{From: from, To: to, Result: result, Detail: detail})
	return nil
}

// UpdateCheckCount は CheckUpdate の呼び出し回数。
func (f *FakeLicensing) UpdateCheckCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.UpdateChecks
}

// SetUpdate は実行中の CheckUpdate と競合しないように結果を差し替える。
func (f *FakeLicensing) SetUpdate(res licensing.UpdateCheck, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Update, f.UpdateErr = res, err
}

// Reported は届いた報告のコピー。
func (f *FakeLicensing) Reported() []ReportedUpdate {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]ReportedUpdate(nil), f.Reports...)
}

// SetCheck は実行中の Check と競合しないように結果を差し替える。
func (f *FakeLicensing) SetCheck(st licensing.State, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.CheckState, f.CheckErr = st, err
}

// CheckCount は Check の呼び出し回数。
func (f *FakeLicensing) CheckCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Checks
}
