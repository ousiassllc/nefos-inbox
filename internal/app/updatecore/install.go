package updatecore

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
	"github.com/ousiassllc/nefos-inbox/internal/licensing"
	"github.com/ousiassllc/nefos-inbox/internal/update"
)

// reportLimit は結果の報告に待つ上限（失敗は無視する。入れ替えを待たせない）。
const reportLimit = 10 * time.Second

// Install は「今すぐ更新」（L-04）。知らせた新しい版を（まだなら）ダウンロードして検証し、アプリを終了して入れ替える。
// 自動で入れず、利用者が押したときだけ呼ばれる。検証に合わなければ入れ替えず（捨てて verify_failed を報告する。SDK が行う）、
// 失敗しても今の版のまま使い続けられる。送信中・下書きの保存中は VALIDATION（入れ替えない）。
func (s *Service) Install(ctx context.Context) error {
	if s.d.Updates == nil {
		return apperr.New(apperr.Unsupported, "この端末では自動アップデートを使えません。")
	}
	rel, ok := s.d.Updates.Offered()
	if !ok {
		return apperr.New(apperr.Validation, "更新の準備ができていません。")
	}
	if _, err := s.d.Updates.Prepare(ctx, rel); err != nil {
		return installError(err)
	}
	return s.RestartToUpdate()
}

func installError(err error) error {
	switch {
	case errors.Is(err, licensing.ErrUpdateVerify):
		return apperr.Wrap(apperr.Validation, update.UserMessage(err), err)
	case errors.Is(err, update.ErrNotApplicable):
		return apperr.Wrap(apperr.Validation, "更新の対象ではない版です。", err)
	case errors.Is(err, context.Canceled):
		return apperr.Wrap(apperr.Cancelled, "キャンセルしました。", err)
	}
	return apperr.Wrap(apperr.Offline, update.UserMessage(err), err)
}

// Skip は「あとで」（L-04）。同じ版は次の起動まで知らせず、skipped を報告する。
func (s *Service) Skip(ctx context.Context, version string) {
	if s.d.Updates == nil {
		return
	}
	rel, ok := s.d.Updates.Offered()
	if !ok || rel.Version != strings.TrimPrefix(version, "v") {
		return
	}
	s.d.Updates.Skip(rel.Version)
	s.report(ctx, rel.Version, licensing.UpdateSkipped, "")
}

// report は結果を報告する（失敗はログだけ）。呼び出し元の取り消しに引きずられないよう、上限つきの別の ctx で送る。
func (s *Service) report(ctx context.Context, to string, result licensing.UpdateResult, detail string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), reportLimit)
	defer cancel()
	if err := s.d.Licensing.ReportUpdate(ctx, s.d.Version, to, result, detail); err != nil && !errors.Is(err, licensing.ErrNotActivated) {
		s.log().Warn("更新の結果を報告できませんでした", "result", string(result))
	}
}

// ReportPending は前の起動が入れ替えの直前に残した記録を報告する（今の版が入れた版なら installed、そうでなければ install_failed）。
// 送れなかったら記録を残し、次の起動でもう一度送る。キーが無く（解除した）送れないものは、記録を捨てる。
func (s *Service) ReportPending(ctx context.Context) {
	if s.d.Updates == nil {
		return
	}
	p, ok := s.d.Updates.LoadPending()
	if !ok {
		return
	}
	result, detail := licensing.UpdateInstalled, ""
	if strings.TrimPrefix(p.To, "v") != strings.TrimPrefix(s.d.Version, "v") {
		result, detail = licensing.UpdateInstallFailed, "the app started in a version other than the expected one"
	}
	ctx, cancel := context.WithTimeout(ctx, reportLimit)
	defer cancel()
	err := s.d.Licensing.ReportUpdate(ctx, p.From, p.To, result, detail)
	if err == nil || errors.Is(err, licensing.ErrNotActivated) {
		s.d.Updates.ClearPending()
		return
	}
	s.log().Warn("更新の結果を報告できませんでした。次の起動でもう一度送ります", "result", string(result))
}

// RestartToUpdate は「再起動して更新」。ダウンロードと検証が済んだ更新があるときに、アプリを終了して入れ替え、
// 新しい版を起動する。送信中・下書きの保存中は VALIDATION（入れ替えない）。
// 終了は未保存の下書きの保存を待ってから行う（トレイの「終了」と同じ）。
func (s *Service) RestartToUpdate() error {
	if s.d.Updates == nil {
		return apperr.New(apperr.Unsupported, "この端末では自動アップデートを使えません。")
	}
	if err := s.d.Updates.RequestRestart(); err != nil {
		switch {
		case errors.Is(err, update.ErrBusy):
			return apperr.Wrap(apperr.Validation, "送信中または下書きの保存中のため、いまは更新できません。終わってからもう一度お試しください。", err)
		case errors.Is(err, update.ErrNoUpdate):
			return apperr.Wrap(apperr.Validation, "更新の準備ができていません。", err)
		}
		return apperr.FromInfra(err, "")
	}
	if s.d.RequestQuit != nil {
		s.d.RequestQuit()
	}
	return nil
}

// ApplyOnExit はアプリの終了時（main の終了処理。バインディングには出さない）に呼ぶ。利用者が「今すぐ更新」「再起動して更新」を
// 選んでいて、いま安全（送信中・下書きの保存中でない）なときに、入れ替えを始める。始めたら true。
// 始められなかったとき・検証し直して合わなかったときは、記録・報告するだけで、今の版のまま終了する。
func (s *Service) ApplyOnExit(ctx context.Context) bool {
	if s.d.Updates == nil {
		return false
	}
	to := ""
	if st := s.d.Updates.State().Staged; st != nil {
		to = st.Version
	}
	started, err := s.d.Updates.ApplyOnExit()
	switch {
	case errors.Is(err, update.ErrBusy):
		s.log().Info("送信または下書きの保存の途中のため、更新の入れ替えを見送ります")
	case errors.Is(err, update.ErrChecksumMismatch):
		s.log().Error("更新ファイルが検証したあとに変わっていたため、入れ替えません")
		s.report(ctx, to, licensing.UpdateVerifyFailed, "update file changed after verification")
	case err != nil:
		s.log().Error("更新の入れ替えを始められませんでした")
		s.report(ctx, to, licensing.UpdateInstallFailed, "install failed")
	case started:
		s.log().Info("更新の入れ替えを始めました")
	}
	return started
}
