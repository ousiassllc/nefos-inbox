package updatecore

import (
	"context"
	"time"

	"github.com/ousiassllc/nefos-inbox/internal/app/deps"
	"github.com/ousiassllc/nefos-inbox/internal/events"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
)

// checkInterval は定期的な新バージョン確認の間隔（NF-D03。ousiass-license D-22。起動時＋ 6 時間ごと）。
const checkInterval = 6 * time.Hour

// Loop は新バージョンの定期確認。Wails のバインディングには登録しない（main が goroutine で Run を呼ぶ）。
type Loop struct {
	d   *deps.Deps
	svc *Service
}

// NewLoop は Loop を作る。
func NewLoop(d *deps.Deps) *Loop { return &Loop{d: d, svc: New(d)} }

// Run は前の起動の入れ替えの結果を報告したあと、起動時（startup）と 6 時間ごと（periodic）に（有効なときだけ）更新を確認し、
// 新版なら update:available を発行する（自動アップデートが有効なら、確認の中でダウンロードも始まり、進みは update:status で届く）。
// ctx のキャンセルまでブロックする。失敗は記録して次の周期に任せる（利用は止めない）。
func (l *Loop) Run(ctx context.Context) {
	var tick <-chan time.Time
	if l.d.UpdateTicker != nil {
		var stop func()
		tick, stop = l.d.UpdateTicker()
		defer stop()
	} else {
		t := time.NewTicker(checkInterval)
		defer t.Stop()
		tick = t.C
	}
	l.svc.ReportPending(ctx)
	trigger := licensing.TriggerStartup
	for {
		l.checkAndEmit(ctx, trigger)
		trigger = licensing.TriggerPeriodic
		select {
		case <-ctx.Done():
			return
		case <-tick:
		}
	}
}

func (l *Loop) checkAndEmit(ctx context.Context, trigger licensing.UpdateTrigger) {
	info, err := l.svc.Check(ctx, trigger)
	if err != nil {
		if ctx.Err() == nil {
			l.svc.log().Info("更新確認に失敗", "trigger", string(trigger))
		}
		return
	}
	if info.Available && !l.d.Updates.IsSkipped(info.Version) {
		l.d.Events.Emit(events.UpdateAvailable, events.UpdateAvailablePayload{
			Version: info.Version, CurrentVersion: info.CurrentVersion, Notes: info.Notes, Size: info.Size,
		})
	}
}
