package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// YouTube の設定を変える依頼の失敗の要約（公開の設計の「YouTubeの設定を変える」の failed の code）。
const (
	summaryYouTubeUpdateUnknown = "送った後にYouTubeの答えが届かなかった。もう一度試すと同じ値を送り直す"
	summaryYouTubeVideoNotFound = "YouTubeに動画が見つからない。YouTubeで消されたか、別のアカウントの動画かもしれない"
	summaryYouTubeUploadMissing = "YouTubeに上げた動画の記録が無いため、設定を変えられない"
	summaryYouTubeNotOwner      = "つないだYouTubeのアカウントが、この動画の持ち主でない。別のアカウントで上げた動画かもしれない"
)

// youtubeUpdateFailures は、YouTube の設定を変えられなかった理由と、失敗の要約の対応。表に無い誤りは「YouTubeに送れない」にする。
var youtubeUpdateFailures = []struct {
	err     error
	summary string
}{
	{err: ErrYouTubeAuthRequired, summary: summaryYouTubeAuth},
	{err: ErrYouTubeQuotaExceeded, summary: summaryYouTubeQuota},
	{err: ErrYouTubeVideoNotFound, summary: summaryYouTubeVideoNotFound},
	{err: ErrYouTubeNotOwner, summary: summaryYouTubeNotOwner},
	{err: ErrYouTubeInvalidMetadata, summary: summaryYouTubeMetadata},
	{err: ErrYouTubeResultUnknown, summary: summaryYouTubeUpdateUnknown},
}

// runYouTubeUpdate は、YouTube に上げた動画の公開の設定か題を変える（公開の設計の「YouTubeに上げる・YouTubeの設定を変える」の4。
// 作成の AI を通さない）。検査は許可の有無、動画の ID の記録の順にする（「YouTubeの設定を変える」の検査順）。対象の動画の行が
// 削除済みか消えていても送る。非公開にする依頼で YouTube に動画が無いか、つないだアカウントが持ち主でなければ、隠す動画が
// 無いか隠せないので完了にし、記録は変えない。
func (w *QueueWorker) runYouTubeUpdate(ctx context.Context, r *request.Request) outcome {
	token, o := w.youtubeAccessToken(ctx)
	if o != nil {
		return *o
	}

	change := r.YouTubeChange()

	if _, err := w.records.YouTubeUploads.FindByID(ctx, change.YouTubeVideoID); err != nil {
		if errors.Is(err, youtubeupload.ErrNotFound) {
			return failed(summaryYouTubeUploadMissing)
		}

		return failed(fmt.Sprintf("YouTubeに上げた動画の記録を読めない: %v", err))
	}

	privacy, err := w.clients.YouTubeUpdate.UpdateVideo(ctx, token, YouTubeVideoChange{
		ID: change.YouTubeVideoID.String(), Privacy: string(change.Privacy), Title: change.Title,
	})
	if change.Hides() {
		if message, ok := hideSkipped(err); ok {
			w.logQuietly(ctx, r.ID(), requestlog.LevelWarn, message+change.YouTubeVideoID.String())

			return outcome{kind: outcomeDone}
		}
	} else if errors.Is(err, ErrYouTubeVideoNotFound) && w.reuploadable(ctx, r) {
		w.logQuietly(ctx, r.ID(), requestlog.LevelWarn,
			"YouTubeに動画が見つからないため、上げ直す依頼に切り替えた: "+change.YouTubeVideoID.String())

		return outcome{kind: outcomeDone, reupload: true}
	}

	if err != nil {
		return w.youtubeUpdateFailed(ctx, r, err)
	}

	retitled := change.Title != ""

	if privacy == "" {
		return outcome{kind: outcomeDone, retitled: retitled}
	}

	parsed, err := youtubeupload.ParsePrivacy(privacy)
	if err != nil {
		return failed("YouTubeが返した公開の設定が読めない: " + privacy)
	}

	return outcome{kind: outcomeDone, privacy: parsed, retitled: retitled}
}

// reuploadable は、YouTube で消えた動画の設定を変える依頼 r の代わりに、上げ直す依頼を作れるか（r が完了の動画を持つか）を返す。
func (w *QueueWorker) reuploadable(ctx context.Context, r *request.Request) bool {
	if r.VideoID() == "" {
		return false
	}

	v, err := w.records.Videos.FindByID(ctx, r.VideoID())

	return err == nil && v.State() == video.StateReady
}

// enqueueReupload は、YouTube で消えた動画の設定を変える依頼 r の代わりに、その動画を YouTube に上げ直す依頼を、r と同じ公開の
// 処理の run の依頼として待ちの最後に足す（限定公開に戻す依頼を作り直し続けて抜け出せなくならないように。人が決めた
// （2026-12-09、PR #253 の質問で答えた））。呼び手のトランザクションの中で呼ぶ。切り替えなければ何もしない。
func (w *QueueWorker) enqueueReupload(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	if !o.reupload {
		return nil
	}

	v, err := w.records.Videos.FindByID(ctx, r.VideoID())
	if err != nil {
		return fmt.Errorf("find video to reupload: %w", err)
	}

	position, err := w.records.Reuploads.MaxQueuePosition(ctx)
	if err != nil {
		return fmt.Errorf("max queue position: %w", err)
	}

	upload, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: position + 1}, now)
	if err != nil {
		return fmt.Errorf("new reupload request: %w", err)
	}

	if err = w.records.Reuploads.CreateInRunOf(ctx, upload, r.ID()); err != nil {
		return fmt.Errorf("create reupload request: %w", err)
	}

	return nil
}

// hideSkipped は、非公開にする依頼の誤り err が、隠さずに完了にしてよいもの（動画が無い、持ち主でない）なら、ログの文を返す。
func hideSkipped(err error) (string, bool) {
	switch {
	case errors.Is(err, ErrYouTubeVideoNotFound):
		return "YouTubeに動画が見つからないため、非公開にする動画は無い: ", true
	case errors.Is(err, ErrYouTubeNotOwner):
		return "つないだアカウントが持ち主でないため、非公開にできない: ", true
	}

	return "", false
}

// youtubeUpdateFailed は、YouTube の設定を変えられなかったときの結果を決め、理由をログに残す。
func (w *QueueWorker) youtubeUpdateFailed(ctx context.Context, r *request.Request, err error) outcome {
	if o, stopped := stoppedOutcome(ctx); stopped {
		return o
	}

	w.logQuietly(ctx, r.ID(), requestlog.LevelError, err.Error())

	for _, f := range youtubeUpdateFailures {
		if errors.Is(err, f.err) {
			return failed(f.summary)
		}
	}

	return failed("YouTubeに送れない: " + err.Error())
}

// settleYouTubeUpdate は、設定を変え終えた依頼を、公開の設定を記録してから完了にする（設計書の「YouTubeの設定を変える」の
// 応答と状態の対応の「privacyとprivacy_changed_atを保存する」）。題だけを変えたときと、YouTube に動画が無かったときは記録を変えない。
func (w *QueueWorker) settleYouTubeUpdate(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	if err := w.recordYouTubeChange(ctx, r, o, now); err != nil {
		return err
	}

	if err := w.enqueueReupload(ctx, r, o, now); err != nil {
		return err
	}

	if err := r.Complete(now); err != nil {
		return err
	}

	message := "YouTubeの題を変えた"

	switch {
	case o.reupload:
		message = "YouTubeに動画が無いため、上げ直す依頼を入れた"
	case o.privacy != "":
		message = "YouTubeの公開の設定を変えた: " + string(o.privacy)
	}

	return w.appendLog(ctx, r.ID(), requestlog.LevelInfo, message)
}

// recordYouTubeChange は、YouTube が返した変えた後の公開の設定 o.privacy と、変え終えた題を youtube_uploads に記録する。
// 取り消しより先に変え終えていたときも、YouTube と記録が食い違わないよう記録する。呼び手のトランザクションの中で呼ぶ。
// 設定を変える依頼でなければ、または公開の設定も題も変え終えていなければ何もしない。
func (w *QueueWorker) recordYouTubeChange(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	if r.Kind() != request.KindYouTubeUpdate || (o.privacy == "" && !o.retitled) {
		return nil
	}

	u, err := w.records.YouTubeUploads.FindByID(ctx, r.YouTubeChange().YouTubeVideoID)
	if err != nil {
		return fmt.Errorf("find youtube upload: %w", err)
	}

	if o.retitled {
		if err = u.ChangeTitle(r.YouTubeChange().Title); err != nil {
			return err
		}

		if err = w.records.YouTubeUploads.UpdateTitle(ctx, u); err != nil {
			return fmt.Errorf("update youtube title: %w", err)
		}
	}

	if o.privacy == "" {
		return nil
	}

	if err = u.ChangePrivacy(o.privacy, now); err != nil {
		return err
	}

	if err = w.records.YouTubeUploads.UpdatePrivacy(ctx, u); err != nil {
		return fmt.Errorf("update youtube privacy: %w", err)
	}

	return nil
}

// hideCanceledUpload は、取り消しより先に上げ終えた動画 o.youtubeVideoID を非公開にする依頼を、待ちの最後に入れる
// （取り消した学習者は、その動画を出すつもりが無いため）。呼び手のトランザクションの中で呼ぶ。上げ終えていなければ何もしない。
func (w *QueueWorker) hideCanceledUpload(ctx context.Context, r *request.Request, o outcome, now time.Time) error {
	if o.youtubeVideoID == "" {
		return nil
	}

	position, err := w.records.YouTubeUpdateRequests.MaxQueuePosition(ctx)
	if err != nil {
		return fmt.Errorf("find max queue position: %w", err)
	}

	hide, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
		ProjectID: r.ProjectID(),
		VideoID:   r.VideoID(),
		Change: request.YouTubeChange{
			YouTubeVideoID: o.youtubeVideoID, Privacy: youtubeupload.PrivacyPrivate,
		},
		QueuePosition: position + 1,
	}, now)
	if err != nil {
		return fmt.Errorf("new youtube update request: %w", err)
	}

	if err = w.records.YouTubeUpdateRequests.Create(ctx, hide); err != nil {
		return fmt.Errorf("create youtube update request: %w", err)
	}

	return w.appendLog(ctx, r.ID(), requestlog.LevelInfo,
		"取り消しより先に上がった動画を非公開にする依頼を入れた: "+o.youtubeVideoID.String())
}
