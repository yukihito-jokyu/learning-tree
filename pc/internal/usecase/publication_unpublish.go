package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// UnpublishPublicationInput は、公開をやめるの入力（公開の設計の「公開をやめる」の project_id）。
type UnpublishPublicationInput struct {
	ProjectID string
}

// UnpublishPublicationOutput は、公開をやめる処理を始めた結果（started の run_id）。
type UnpublishPublicationOutput struct {
	RunID string
}

// Unpublish は公開をやめる（公開の設計の「公開をやめる」）。検査順は、有無、公開の状態の順にする。公開中・準備中・反映中なら
// 公開をやめているにし、公開をやめている間なら状態を変えずに、どちらも新しい run を付ける。同じトランザクションで、前の run の
// 依頼を片付け（stopRequests）、限定公開のアップロードを非公開にする依頼を新しい run で入れる（enqueueStopHides）。
// 取り次ぎ役の公開の情報は、公開の処理役が消す（PublicationWorker.advanceStopping）。
func (uc *PublicationUsecase) Unpublish(
	ctx context.Context, in UnpublishPublicationInput,
) (*UnpublishPublicationOutput, error) {
	id, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	var (
		out     UnpublishPublicationOutput
		changed int
	)

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		pub, stopErr := uc.stop(ctx, id)
		if stopErr != nil {
			return stopErr
		}

		canceled, settleErr := stopRequests(ctx, uc.records.Requests, pub, uc.now())
		if settleErr != nil {
			return settleErr
		}

		created, hideErr := enqueueStopHides(ctx, uc.stopHideRecords(), pub, uc.now())
		if hideErr != nil {
			return hideErr
		}

		out, changed = UnpublishPublicationOutput{RunID: pub.RunID().String()}, canceled+created

		return nil
	})
	if err != nil {
		return nil, err
	}

	uc.clients.Queue.Wake()
	uc.clients.Publisher.Advance()
	uc.clients.Notifier.PublicationChanged(ctx, id.String())

	if changed > 0 {
		uc.clients.Notifier.QueueChanged(ctx, "")
	}

	return &out, nil
}

// stop は、プロジェクト id の公開を読み、公開をやめているにして保存する。公開の設定がまだ無いか公開していなければ
// STATE_CONFLICT（unpublished）にする。
func (uc *PublicationUsecase) stop(ctx context.Context, id project.ID) (*publication.Publication, error) {
	if _, err := uc.records.Projects.FindByID(ctx, id); err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	pub, err := uc.records.Publications.FindByProject(ctx, id)
	if errors.Is(err, publication.ErrNotFound) {
		return nil, &StateConflictError{CurrentState: string(publication.StateUnpublished)}
	}

	if err != nil {
		return nil, fmt.Errorf("find publication: %w", err)
	}

	if err = pub.Unpublish(); errors.Is(err, publication.ErrInvalidTransition) {
		return nil, &StateConflictError{CurrentState: string(pub.State())}
	}

	if err = uc.records.Publications.Update(ctx, pub); err != nil {
		return nil, fmt.Errorf("save publication: %w", err)
	}

	return pub, nil
}

// stopRequests は、公開をやめた pub のプロジェクトの YouTube の依頼を片付け、取り消した本数を返す（呼び手のトランザクションの中で呼ぶ）。
//   - 待ちと失敗の依頼は取り消す（設計書の「待ちの公開の依頼は取り消した」。失敗も取り消すのは、公開をやめた後に「もう一度」されて
//     動画が限定公開に戻るのを防ぐため。人が決めた（2026-12-09、PR #257 の質問で答えた））。ただし待ちの非公開にする依頼は、新しい run に移して
//     そのまま待たせる（作り直すのは失敗か取り消しになったものだけ。確かめ方 C054）。
//   - 作成中の依頼は新しい run に移す。終わるまで公開をやめ終えず、上げ終えたら公開の処理役が非公開にする依頼を足す
//     （並行制御「publicationsの状態とrun_id、published…」）。
//   - 取り消し中の依頼はそのままにする（止まるのを待つ）。
//
// 公開の処理役も、削除中のプロジェクトの run に取り消しの依頼があるとき、同じ規則で新しい run に作り直す（人が決めた（2026-12-10、PR #264 の質問で答えた））。
func stopRequests(
	ctx context.Context, requests PublishRequestRepository, pub *publication.Publication, now time.Time,
) (int, error) {
	open, err := requests.ListOpenYouTubeByProject(ctx, pub.ProjectID())
	if err != nil {
		return 0, fmt.Errorf("list open youtube requests: %w", err)
	}

	var adopt []request.ID

	canceled := 0

	for _, r := range open {
		hide := r.Kind() == request.KindYouTubeUpdate && r.YouTubeChange().Hides()

		switch {
		case r.State() == request.StateRunning, hide && r.State() == request.StateWaiting:
			adopt = append(adopt, r.ID())
		case r.State() == request.StateWaiting, r.State() == request.StateFailed:
			if err := r.Cancel(now); err != nil {
				return 0, fmt.Errorf("cancel youtube request: %w", err)
			}

			if err := requests.UpdateState(ctx, r); err != nil {
				return 0, fmt.Errorf("save canceled youtube request: %w", err)
			}

			canceled++
		}
	}

	if len(adopt) == 0 {
		return canceled, nil
	}

	if err := requests.AdoptRequests(ctx, pub.RunID(), adopt); err != nil {
		return 0, fmt.Errorf("adopt requests: %w", err)
	}

	return canceled, nil
}

func (uc *PublicationUsecase) stopHideRecords() stopHideRecords {
	return stopHideRecords{requests: uc.records.Requests, uploads: uc.records.Uploads, videos: uc.records.Videos}
}

// stopHideRecords は、enqueueStopHides が読み書きする記録。
type stopHideRecords struct {
	requests PublishRequestRepository
	uploads  YouTubeUploadRepository
	videos   VideoRepository
}

// enqueueStopHides は、公開をやめている pub のプロジェクトの限定公開の全てのアップロード（今の行でないものと、動画の行が消えたものを
// 含む）のうち、pub の run にまだ非公開にする依頼が無いものに、非公開にする依頼を run で待ちの最後に入れ、入れた本数を返す
// （公開の設計の「公開する・反映する・公開をやめる」の6。呼び手のトランザクションの中で呼ぶ）。run の依頼は状態を問わずに見るので、
// 完了したのに記録が限定公開のまま（YouTube に動画が無かった）のアップロードと、失敗のまま学習者を待つ依頼には重ねない。
// 動画の行があるアップロードだけ、依頼に動画を結ぶ（作成キューに題を出すため。行が消えた動画は結べない）。
// run の外の、待ちか作成中の非公開にする依頼があるアップロード（公開をやめると押した後に、上げ終えた後の取り消しや30日後の掃除が
// 入れたもの）には重ねず、その依頼を run に移して、終わるまでやめ終えないようにする（見直しの案。人が決めた（2026-12-09、PR #257 の
// 質問で答えた））。
func enqueueStopHides(
	ctx context.Context, recs stopHideRecords, pub *publication.Publication, now time.Time,
) (int, error) {
	uploads, err := recs.uploads.ListUnlistedByProject(ctx, pub.ProjectID())
	if err != nil {
		return 0, fmt.Errorf("list unlisted youtube uploads: %w", err)
	}

	inRun, err := recs.requests.ListByRun(ctx, pub.RunID())
	if err != nil {
		return 0, fmt.Errorf("list requests of run: %w", err)
	}

	adopted, err := adoptOutsideHides(ctx, recs.requests, pub, uploads, inRun)
	if err != nil {
		return 0, err
	}

	inRun = append(inRun, adopted...)

	uploads = slices.DeleteFunc(uploads, func(u *youtubeupload.YouTubeUpload) bool {
		return slices.ContainsFunc(inRun, func(r *request.Request) bool { return hides(r, u) })
	})
	if len(uploads) == 0 {
		return 0, nil
	}

	videos, err := recs.videos.ListByProject(ctx, pub.ProjectID())
	if err != nil {
		return 0, fmt.Errorf("list videos: %w", err)
	}

	position, err := recs.requests.MaxQueuePosition(ctx)
	if err != nil {
		return 0, fmt.Errorf("max queue position: %w", err)
	}

	for _, u := range uploads {
		position++

		videoID := video.ID("")
		if slices.ContainsFunc(videos, func(v *video.Video) bool { return v.ID() == u.VideoID() }) {
			videoID = u.VideoID()
		}

		r, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
			ProjectID: pub.ProjectID(), VideoID: videoID, QueuePosition: position,
			Change: request.YouTubeChange{YouTubeVideoID: u.ID(), Privacy: youtubeupload.PrivacyPrivate},
		}, now)
		if err != nil {
			return 0, err
		}

		if err = recs.requests.CreateInRun(ctx, r, pub.RunID()); err != nil {
			return 0, fmt.Errorf("create youtube hide request: %w", err)
		}
	}

	return len(uploads), nil
}

// adoptOutsideHides は、uploads のどれかを非公開にする、run の外の待ちか作成中の依頼を pub の run に移し、移した依頼を返す。
// inRun は pub の run の依頼。
func adoptOutsideHides(
	ctx context.Context, requests PublishRequestRepository, pub *publication.Publication,
	uploads []*youtubeupload.YouTubeUpload, inRun []*request.Request,
) ([]*request.Request, error) {
	open, err := requests.ListOpenYouTubeByProject(ctx, pub.ProjectID())
	if err != nil {
		return nil, fmt.Errorf("list open youtube requests: %w", err)
	}

	var (
		adopted []*request.Request
		ids     []request.ID
	)

	for _, r := range open {
		if !outsideHide(r, uploads, inRun) {
			continue
		}

		adopted = append(adopted, r)
		ids = append(ids, r.ID())
	}

	if len(ids) == 0 {
		return nil, nil
	}

	if err = requests.AdoptRequests(ctx, pub.RunID(), ids); err != nil {
		return nil, fmt.Errorf("adopt youtube hide requests: %w", err)
	}

	return adopted, nil
}

// outsideHide は、r が run の依頼 inRun に無い、uploads のどれかを非公開にする待ちか作成中の依頼か。
func outsideHide(r *request.Request, uploads []*youtubeupload.YouTubeUpload, inRun []*request.Request) bool {
	if r.State() != request.StateWaiting && r.State() != request.StateRunning {
		return false
	}

	if slices.ContainsFunc(inRun, func(o *request.Request) bool { return o.ID() == r.ID() }) {
		return false
	}

	return slices.ContainsFunc(uploads, func(u *youtubeupload.YouTubeUpload) bool { return hides(r, u) })
}
