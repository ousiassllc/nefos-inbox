package update

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/ousiassllc/nefos-inbox/internal/licensing"
	"github.com/ousiassllc/nefos-inbox/internal/logging"
)

var (
	// ErrNoUpdate は入れ替え待ちの更新が無いことを表す。
	ErrNoUpdate = errors.New("update: 入れ替え待ちの更新がありません")
	// ErrBusy は送信中・下書きの保存中で、いまは入れ替えを始められないことを表す。
	ErrBusy = errors.New("update: 送信または下書きの保存の途中のため、入れ替えられません")
	// ErrNotApplicable は dev ビルド、または今の版より新しくない版を入れ替えの対象にしようとしたことを表す。
	ErrNotApplicable = errors.New("update: 入れ替えの対象ではない版です")
	// ErrUnsupported はこの OS では更新ファイルの入れ替えを行わないことを表す。
	ErrUnsupported = errors.New("update: この OS では自動で入れ替えられません")
	// ErrRelaunch は入れ替えは済んだが、新しい版の起動を頼めなかったことを表す（macOS。次に開けば新しい版）。
	ErrRelaunch = errors.New("update: 入れ替えは済みましたが、新しい版を起動できませんでした")
	// errLaunch はインストーラーを起動できなかったことを表す。
	errLaunch = errors.New("update: インストーラーを起動できません")
)

// Launcher は検証済みの更新ファイル file の入れ替えを始め、入れ替えたあとの新しい版の起動を頼む（アプリはこのあと終了する）。
// Windows は NSIS インストーラーを、起動したプロセスが終わっても生き続ける別プロセスとして起動する（完了は待たない。
// アプリが終了してからインストーラーが入れ替える）。macOS は zip を展開して .app を差し替える（launch_darwin.go）。
type Launcher func(file string) error

// Fetcher は Release の更新ファイルをダウンロードして検証する（*Stager が実装する）。
type Fetcher interface {
	Stage(ctx context.Context, rel Release) (Staged, error)
}

// Failure は直近の失敗。画面へ伝える文面を持つ（機密を含めない）。
type Failure struct {
	Version string
	Message string
	// interrupted は「前回の入れ替えが完了しなかった」の失敗（起動時に設定する）。ダウンロードの成功では消さない。
	interrupted bool
}

// State は Manager の状態のスナップショット。
type State struct {
	Downloading string  // ダウンロード中の版。無ければ空
	Staged      *Staged // 検証済みで入れ替え待ちの更新
	Failure     *Failure
}

// ManagerOptions は Manager の構成。
type ManagerOptions struct {
	Fetcher Fetcher
	Launch  Launcher
	// Busy は送信・下書きの保存の途中か。true のあいだは入れ替えを始めない。nil は常に安全とみなす。
	Busy func() bool
	// OnChange は状態が変わるたびに呼ばれる（画面への通知用。nil 可）。Manager のロックを外して呼ぶ。
	OnChange func(State)
	// Current はいま実行している版。
	Current string
	// Dir はダウンロードの保存先（Stager と同じ）。起動時に、前の更新のファイルを消す（入れ替えの記録は残す）。
	Dir    string
	Logger *slog.Logger
}

// Manager は更新ファイルの用意（ダウンロード・照合）と入れ替えの指示を受け持つ。
// 入れ替えは、利用者が「今すぐ更新」「再起動して更新」を選んだ（RequestRestart）あと、アプリの終了時に、
// 送信中・下書きの保存中でなければ ApplyOnExit が行う（自動では入れ替えない）。新しい版の知らせ（Offered）と、
// 「あとで」にした版（Skip）もここに持つ（周期の確認と画面の操作で共有するため）。
type Manager struct {
	fetcher  Fetcher
	launch   Launcher
	busy     func() bool
	onChange func(State)
	current  string
	dir      string
	pending  *FilePending
	log      *slog.Logger

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	prepareMu sync.Mutex // Prepare を直列化する（ダウンロードの重複を避ける）

	mu          sync.Mutex
	downloading string
	staged      *Staged
	failure     *Failure
	gen         int  // Discard のたびに増える（Discard をまたいだダウンロードの結果を捨てるため）
	restart     bool // 「今すぐ更新」「再起動して更新」が選ばれた（終了時に入れ替える）
	offered     *Release
	skipped     map[string]bool // 「あとで」にした版（次の起動まで知らせない）
}

// NewManager は Manager を作る。Dir があれば、前の更新のファイルを消し、前回の入れ替えが完了していなかったか
// （入れ替えの記録の版が今の版より新しいまま）を調べる。
func NewManager(o ManagerOptions) *Manager {
	m := &Manager{
		fetcher: o.Fetcher, launch: o.Launch, busy: o.Busy, onChange: o.OnChange,
		current: o.Current, dir: o.Dir, log: o.Logger, skipped: map[string]bool{},
	}
	if m.log == nil {
		m.log = slog.Default()
	}
	m.ctx, m.cancel = context.WithCancel(context.Background())
	if m.dir != "" {
		m.pending = NewFilePending(m.dir)
		cleanStaging(m.dir)
		m.checkLastAttempt()
	}
	return m
}

// Close は実行中のダウンロードを中止して終わりを待つ。
func (m *Manager) Close() {
	m.cancel()
	m.wg.Wait()
}

// State は現在の状態を返す。
func (m *Manager) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stateLocked()
}

func (m *Manager) stateLocked() State {
	st := State{Downloading: m.downloading}
	if m.staged != nil {
		s := *m.staged
		st.Staged = &s
	}
	if m.failure != nil {
		f := *m.failure
		st.Failure = &f
	}
	return st
}

func (m *Manager) changed(st State) {
	if m.onChange != nil {
		m.onChange(st)
	}
}

// Prepare は rel の更新ファイルをダウンロードして検証し、入れ替え待ちにする。同じ版が用意済みなら何もしない。
// 正式版でない版（dev ビルド・nightly）で動いているとき、今の版より新しくない版は ErrNotApplicable。失敗しても今の版のまま使い続けられる。
func (m *Manager) Prepare(ctx context.Context, rel Release) (Staged, error) {
	if !licensing.IsReleaseVersion(m.current) || !IsNewer(m.current, rel.Version) {
		return Staged{}, ErrNotApplicable
	}
	m.prepareMu.Lock()
	defer m.prepareMu.Unlock()

	m.mu.Lock()
	if m.staged != nil && m.staged.Version == rel.Version {
		s := *m.staged
		m.mu.Unlock()
		return s, nil
	}
	m.downloading = rel.Version
	gen := m.gen
	st := m.stateLocked()
	m.mu.Unlock()
	m.changed(st)

	staged, err := m.stage(ctx, rel)

	m.mu.Lock()
	m.downloading = ""
	if m.gen != gen { // ダウンロード中に Discard された（自動アップデートがオフになった）。結果は使わない
		if err == nil {
			_ = os.Remove(staged.Path)
		}
		st = m.stateLocked()
		m.mu.Unlock()
		m.changed(st)
		return Staged{}, ErrNotApplicable
	}
	if err != nil {
		m.failure = &Failure{Version: rel.Version, Message: UserMessage(err)}
		st = m.stateLocked()
		m.mu.Unlock()
		m.changed(st)
		return Staged{}, err
	}
	if m.failure != nil && !m.failure.interrupted {
		m.failure = nil // 通信・検証の失敗は、成功したら版にかかわらず消す
	}
	if m.staged != nil && m.staged.Path != staged.Path {
		_ = os.Remove(m.staged.Path) // 古い版の用意済みファイル
		m.restart = false            // 選ばれたのは古い版の入れ替え。新しい版は選び直してもらう
	}
	m.staged = &staged
	st = m.stateLocked()
	m.mu.Unlock()
	m.changed(st)
	return staged, nil
}

// stage は fetcher.Stage を呼ぶ。panic は記録して失敗として返し、Prepare の失敗処理（downloading の解除・failure の記録）に乗せる。
func (m *Manager) stage(ctx context.Context, rel Release) (staged Staged, err error) {
	defer logging.RecoverTo(m.log, "update stage", &err)
	return m.fetcher.Stage(ctx, rel)
}

// PrepareAsync は Prepare をバックグラウンドで行う（手動確認の応答を待たせない）。失敗はログに残し、状態に反映する。
func (m *Manager) PrepareAsync(rel Release) {
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer logging.Recover(m.log, "update prepare") // OnChange の panic など、Prepare の外側用（呼び出し元の recover は届かない）
		if _, err := m.Prepare(m.ctx, rel); err != nil && !errors.Is(err, ErrNotApplicable) && m.ctx.Err() == nil {
			m.log.Warn("更新ファイルの用意に失敗", "version", rel.Version, "err", err)
		}
	}()
}

// Discard は用意済みの更新・失敗の表示・「再起動して更新」の指定を捨てる（自動アップデートをオフにしたとき）。
// 知らせた新しい版（Offered）は残す（オフでも「今すぐ更新」で入れられる）。
// ダウンロード中のものも、完了後に捨てる。
func (m *Manager) Discard() {
	m.mu.Lock()
	m.gen++
	m.discardLocked()
	m.failure = nil
	m.restart = false
	st := m.stateLocked()
	m.mu.Unlock()
	m.changed(st)
}

// discardLocked は用意済みの更新を空にしてファイルを消す。
func (m *Manager) discardLocked() {
	if m.staged != nil {
		_ = os.Remove(m.staged.Path)
		m.staged = nil
	}
}

func (m *Manager) isBusy() bool { return m.busy != nil && m.busy() }

// RequestRestart は「今すぐ更新」「再起動して更新」。入れ替え待ちの更新があり、いま安全（送信中・下書きの保存中でない）なら、
// 終了時に入れ替える指定を立てる。呼び出し側はこのあとアプリを終了する。
func (m *Manager) RequestRestart() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.staged == nil {
		return ErrNoUpdate
	}
	if m.isBusy() {
		return ErrBusy
	}
	m.restart = true
	return nil
}

// ApplyOnExit はアプリの終了時に呼ぶ。利用者が RequestRestart で入れ替えを選んでいて、入れ替え待ちの更新があり、
// いま安全（送信中・下書きの保存中でない）なら、入れ替えを始めて true を返す（自動では入れ替えない）。
// 入れ替えの直前にファイルを検証したときのハッシュと照合し直し、一致しなければ破棄する。送信中・下書きの保存中は ErrBusy（入れ替えない）。
// 入れ替えの前に、前の版と入れる版を記録する（次の起動で installed か install_failed を報告する）。
func (m *Manager) ApplyOnExit() (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.staged == nil || !m.restart {
		return false, nil
	}
	if m.isBusy() {
		return false, ErrBusy
	}
	got, err := hashFile(m.staged.Path)
	if err != nil {
		m.discardLocked()
		return false, fmt.Errorf("update: 用意した更新ファイルを読めません: %w", err)
	}
	if got != m.staged.SHA256 {
		m.discardLocked()
		return false, ErrChecksumMismatch
	}
	m.recordAttempt(m.staged.Version)
	if err := m.launch(m.staged.Path); err != nil {
		if errors.Is(err, ErrRelaunch) {
			// macOS: 入れ替えは済んでいる。記録は残し、次の起動（新しい版）で installed を報告する
			m.log.Warn("更新の入れ替えは済みましたが、新しい版を起動できませんでした。次に開けば新しい版です")
			return true, nil
		}
		m.ClearPending()
		return false, fmt.Errorf("%w: %w", errLaunch, err)
	}
	return true, nil
}

func (m *Manager) recordAttempt(version string) {
	if m.pending == nil {
		return
	}
	if err := m.pending.Save(Pending{From: m.current, To: version}); err != nil {
		m.log.Warn("更新の入れ替えの記録を書けません", "err", err)
	}
}
