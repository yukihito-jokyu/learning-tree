package usecase

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// ListVideoInput は、動画の一覧を読むプロジェクト（設計書の「記録を読み取る」の op=map の project_id）。
type ListVideoInput struct {
	ProjectID string
}

// GetVideoInput は、再生の枠で開く動画（設計書の「動画を再生し再生した範囲を記録する」）。
type GetVideoInput struct {
	VideoID string
}

// RenameVideoInput は、動画の題を変えるときの入力（設計書の「動画の題を変える」）。ExpectedRevision は画面が持っている版。
type RenameVideoInput struct {
	VideoID          string
	Title            string
	ExpectedRevision int64
}

// PreviewDeleteVideoInput は、削除の前に一緒に消える本数を数えるときの入力（設計書の「動画を削除する」の confirm=false）。
type PreviewDeleteVideoInput struct {
	VideoID string
}

// DeleteVideoInput は、動画を削除するときの入力（設計書の「動画を削除する」の confirm=true）。
type DeleteVideoInput struct {
	VideoID string
}

// ExportVideoInput は、書き出しを頼むときの入力（設計書の「書き出しを頼む」）。Formats は mp4・pptx の1〜2個。
type ExportVideoInput struct {
	VideoID string
	Formats []string
}

// ExportVideoOutput は、作った書き出しの依頼の ID。
type ExportVideoOutput struct {
	RequestID string
}

// PreviewDeleteVideoOutput は、削除すると一緒に消える、削除していない子孫の本数。
type PreviewDeleteVideoOutput struct {
	DescendantCount int64
}

// DeleteVideoOutput は、削除のまとまりの ID と、削除の印を付けた本数（対象を含む）。
type DeleteVideoOutput struct {
	DeleteGroupID string
	DeletedCount  int64
}

// VideoOutput は、プロジェクトの中の1本の動画。DurationMs は作成中は 0。Revision は題を変えるときに送る版。
// ParentVideoID・CutTimeMs・Term は派生の切り出し元で、元の動画は空と 0。NeedsCutCheck は切り出し点を確かめてほしい派生か。
// Folder は動画のフォルダの絶対パスで、再生の枠に動画の HTML を配るときに使う。
// Watched は PC アプリで再生した範囲を始まりの順に並べたもので、Failed は作成の依頼が失敗している作成中の動画か。
// Collapsed は、この派生へ出る枝を閉じているか（閉じていれば、この派生とそこから先の派生をマップから隠す）。
// StartImage・CutImage は、持っている始まりと切り出し点の画面の画像の名前で、無ければ空。名前は画像に写る中身が変わると変わる。
// この5つは一覧（op=map）でだけ入れる。ContentRevision は内容の版で、動画の中身を変えると上がる（画面は上がったら再生の枠を読み直す）。
type VideoOutput struct {
	ID            string
	ParentVideoID string
	CutTimeMs     int64
	Term          string
	Title         string
	State         string
	DurationMs    int64
	NeedsCutCheck bool
	Revision      int64
	Folder        string
	Watched       []WatchedRangeOutput
	Failed        bool
	Collapsed     bool
	StartImage    string
	CutImage      string

	ContentRevision int64
	// YouTubeVideoID は、今の内容の版が YouTube に限定公開で上がっている完了の動画の YouTube の動画の ID で、無ければ空。
	// 一覧（op=map）でだけ入れ、画面はあれば YouTube の埋め込みで再生する（設計書の「動画を再生し再生した範囲を記録する」の1）。
	// Reflect は、公開中か反映中のプロジェクトで、今の内容の版を埋め込めず次の反映で載る完了の動画の理由（ReflectFixed か
	// ReflectNew）で、それ以外は空。一覧でだけ入れる。
	YouTubeVideoID string
	Reflect        string
}

// VideoListOutput は、プロジェクトの動画の一覧。
type VideoListOutput struct {
	Items []VideoOutput
}

// deletion は、削除する動画と、一緒に消える削除していない子孫と、それらの取り消していない依頼（待ち・作成中・取り消し中・失敗）。
type deletion struct {
	target      *video.Video
	descendants []*video.Video
	requests    []*request.Request
}

// failedDescendants は、作成に失敗した子孫（作成中の子孫）を返す。進行中の依頼を持つ子孫は findDeletion が断るので、残る作成中は失敗だけ。
func (d *deletion) failedDescendants() []*video.Video {
	var out []*video.Video

	for _, v := range d.descendants {
		if v.State() == video.StateMaking {
			out = append(out, v)
		}
	}

	return out
}

// readyVideos は、削除の印を付ける、対象と完了の子孫を返す。
func (d *deletion) readyVideos() []*video.Video {
	out := []*video.Video{d.target}

	for _, v := range d.descendants {
		if v.State() == video.StateReady {
			out = append(out, v)
		}
	}

	return out
}

// requestsOf は、videos の動画の依頼を返す。
func (d *deletion) requestsOf(videos []*video.Video) []*request.Request {
	var out []*request.Request

	for _, r := range d.requests {
		if slices.ContainsFunc(videos, func(v *video.Video) bool { return v.ID() == r.VideoID() }) {
			out = append(out, r)
		}
	}

	return out
}

// deleteResult は、削除で確定したことと、確定の後に知らせ・片付けるもの。
type deleteResult struct {
	out       DeleteVideoOutput
	projectID string
	canceled  []request.ID
	folders   []string
}

// VideoRecords は、VideoUsecase が読み書きする記録。Deletions と Requests は、削除で子孫と依頼を読み書きするのに使う。
// Reparents は、派生の切り出し元を付け替えるのに使う。
// Exports は、書き出しの依頼を足すのに使う。
// Branches は、一覧（op=map）に閉じている枝を付けるのに使う。Fixes は、手直しで内容の版を書くのに使う。
// YouTubeUploads は、一覧（op=map）に埋め込んで再生する YouTube の動画を付けるのに使う。
type VideoRecords struct {
	Videos    VideoRepository
	Deletions VideoDeletionRepository
	Reparents VideoReparentRepository
	Projects  ProjectRepository
	Ranges    WatchedRangeRepository
	Requests  RequestDeletionRepository
	Exports   RequestEnqueueRepository
	Branches  CollapsedBranchRepository
	Fixes     VideoFixRepository
	// Settings は、スマホからの手直しの保存で、判定に使う作成の AI（設定の既定）を読むのに使う。
	Settings AppSettingRepository

	YouTubeUploads YouTubeUploadRepository
	// Publications は、一覧で次の反映で載る動画に印を付けるのに、公開の状態と範囲を読む（#306）。
	Publications PublicationRepository
}

// VideoClients は、VideoUsecase が呼ぶ外とのつなぎ。Folders は削除で取り消した作成の依頼の作りかけのフォルダを消すのに、
// Waker は書き出しの依頼を足した後に作成の処理役を起こすのに使う。
// Images は画面の画像があるかを確かめて読むのに、ImageWaker は一覧で足りない画像を画面の画像の処理役に頼むのに使う。
// Files は手直しで動画のファイルを読み書きするのに使う。Agents は、スマホからの手直しの保存を、設定の既定の作成の AI と
// つながっていなければ断るのに使う。
type VideoClients struct {
	Folders    FolderClient
	Waker      QueueWaker
	Images     ImageClient
	ImageWaker ImageWaker
	Files      VideoFileClient
	Agents     AgentStateReader
}

// VideoUsecase は、動画の操作（マップの一覧、再生の枠で開く動画、題を変える、削除する、切り出し元を付け替える）。
type VideoUsecase struct {
	videos    VideoRepository
	deletions VideoDeletionRepository
	reparents VideoReparentRepository
	projects  ProjectRepository
	ranges    WatchedRangeRepository
	requests  RequestDeletionRepository
	exports   RequestEnqueueRepository
	branches  CollapsedBranchRepository
	fixes     VideoFixRepository
	settings  AppSettingRepository
	uploads   YouTubeUploadRepository
	tx        TxManager
	notifier  Notifier
	folders   FolderClient
	waker     QueueWaker
	images    ImageClient
	// imageWaker は、一覧で足りない画面の画像を、画面の画像の処理役に頼む。
	imageWaker ImageWaker
	files      VideoFileClient
	agents     AgentStateReader
	now        func() time.Time
	// fixing は、手直しの保存を1本ずつにする（ファイルを読んで書き戻す間に、別の保存が同じファイルを書かないように）。
	fixing sync.Mutex
	// publications は、一覧で次の反映で載る動画に印を付けるのに、公開の状態と範囲を読む。
	publications PublicationRepository
}

// NewVideoUsecase は VideoUsecase を作る。
func NewVideoUsecase(records VideoRecords, tx TxManager, notifier Notifier, clients VideoClients) *VideoUsecase {
	return &VideoUsecase{
		videos:     records.Videos,
		deletions:  records.Deletions,
		reparents:  records.Reparents,
		projects:   records.Projects,
		ranges:     records.Ranges,
		requests:   records.Requests,
		exports:    records.Exports,
		branches:   records.Branches,
		fixes:      records.Fixes,
		settings:   records.Settings,
		uploads:    records.YouTubeUploads,
		tx:         tx,
		notifier:   notifier,
		folders:    clients.Folders,
		waker:      clients.Waker,
		images:     clients.Images,
		imageWaker: clients.ImageWaker,
		files:      clients.Files,
		agents:     clients.Agents,
		now:        time.Now,

		publications: records.Publications,
	}
}

// Export は、完了の動画の書き出しの依頼を作って作成キューに入れる（設計書の「書き出しを頼む」と「MP4とPowerPointに書き出す」の1〜2）。
// 検査は、動画の ID の形、形式の配列、動画の有無（削除済みは無いとする）と状態、の順にする。完了でなければ今の状態を付けた
// *StateConflictError を返す。同じ形式の書き出しが待ちにあっても、別の依頼として作る（設計書の「再送・重複」）。
// 確定の後に作成キューが変わったことを知らせ、処理役を起こす。動画の状態は変えないので、マップの知らせは出さない。
func (uc *VideoUsecase) Export(ctx context.Context, in ExportVideoInput) (*ExportVideoOutput, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, err
	}

	formats, err := request.ParseFormats(in.Formats)
	if err != nil {
		return nil, err
	}

	var r *request.Request

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		v, txErr := uc.videos.FindByID(ctx, id)
		if txErr != nil {
			return fmt.Errorf("find video: %w", txErr)
		}

		if v.State() == video.StateDeleted {
			return video.ErrNotFound
		}

		if v.State() != video.StateReady {
			return &StateConflictError{CurrentState: string(v.State())}
		}

		maxPosition, txErr := uc.exports.MaxQueuePosition(ctx)
		if txErr != nil {
			return fmt.Errorf("find max queue position: %w", txErr)
		}

		r, txErr = request.NewExport(
			request.Export{Video: v, Formats: formats, QueuePosition: maxPosition + 1},
			uc.now(),
		)
		if txErr != nil {
			return fmt.Errorf("new export request: %w", txErr)
		}

		if txErr = uc.exports.Create(ctx, r); txErr != nil {
			return fmt.Errorf("create export request: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	uc.notifier.QueueChanged(ctx, r.ID().String())
	uc.waker.Wake()

	return &ExportVideoOutput{RequestID: r.ID().String()}, nil
}

// Get は、再生の枠で開く動画を返す。再生できるのは完了の動画だけで、ほかの状態なら StateConflictError を返す。
func (uc *VideoUsecase) Get(ctx context.Context, in GetVideoInput) (*VideoOutput, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, err
	}

	v, err := uc.videos.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find video: %w", err)
	}

	if !v.Playable() {
		return nil, &StateConflictError{CurrentState: string(v.State())}
	}

	p, err := uc.projects.FindByID(ctx, v.ProjectID())
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	out := newVideoOutput(v)
	out.Folder = videoFolder(v, p)

	return &out, nil
}

// Rename は動画の題を変える（設計書の「動画の題を変える」）。検査は、ID の形と題の文字数、動画の有無（削除済みは無いとする）、
// 版、の順にする。作成中と完了の動画を変えられ、版が違えば ErrRevisionConflict を返して何も変えない。
// 画面は答えでマップを読み直すので、知らせ（map_changed）は出さない（rules 4.4）。
func (uc *VideoUsecase) Rename(ctx context.Context, in RenameVideoInput) (*VideoOutput, error) {
	id, parseErr := video.ParseID(in.VideoID)
	if parseErr != nil {
		return nil, parseErr
	}

	if err := video.ValidateTitle(in.Title); err != nil {
		return nil, err
	}

	var out VideoOutput

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		v, err := uc.videos.FindByID(ctx, id)
		if err != nil {
			return fmt.Errorf("find video: %w", err)
		}

		if v.State() == video.StateDeleted {
			return video.ErrNotFound
		}

		if v.Revision() != in.ExpectedRevision {
			return ErrRevisionConflict
		}

		if err := v.Rename(in.Title, uc.now()); err != nil {
			return err
		}

		if err := uc.videos.Rename(ctx, v); err != nil {
			return fmt.Errorf("rename video: %w", err)
		}

		out = newVideoOutput(v)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

// PreviewDelete は、削除すると一緒に消える、削除していない子孫の本数を数える（設計書の「動画を削除する」の confirm=false）。
// 断る条件は Delete と同じにし、削除の確認を開いたときに断ることを示せるようにする。記録は変えない。
func (uc *VideoUsecase) PreviewDelete(
	ctx context.Context,
	in PreviewDeleteVideoInput,
) (*PreviewDeleteVideoOutput, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, err
	}

	var count int64

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		d, txErr := uc.findDeletion(ctx, id)
		if txErr != nil {
			return txErr
		}

		count = int64(len(d.descendants))

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &PreviewDeleteVideoOutput{DescendantCount: count}, nil
}

// Delete は、動画とその子孫を削除する（設計書の「動画を削除する」の confirm=true と遷移「ready → deleted（削除する）」）。
// 検査は、ID の形、動画の有無と状態、動画か子孫の進行中の依頼、の順にする（findDeletion）。
// 1つのトランザクションで、作成に失敗した子孫の依頼を取り消し済みにして作成中の行を消し（遷移「failed → canceled（失敗をやめる）」）、
// 対象と完了の子孫に同じ削除のまとまりの ID と削除の印を付ける。確定の後に、マップと、取り消した依頼の作成キューが変わったことを知らせ、
// 取り消した依頼の作りかけのフォルダを消す。
func (uc *VideoUsecase) Delete(ctx context.Context, in DeleteVideoInput) (*DeleteVideoOutput, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, err
	}

	var res deleteResult

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		d, txErr := uc.findDeletion(ctx, id)
		if txErr != nil {
			return txErr
		}

		res, txErr = uc.deleteGroup(ctx, d)

		return txErr
	})
	if err != nil {
		return nil, err
	}

	uc.notifier.MapChanged(ctx, res.projectID)

	for _, rid := range res.canceled {
		uc.notifier.QueueChanged(ctx, rid.String())
	}

	for _, folder := range res.folders {
		removeLeftFolder(ctx, uc.folders, folder)
	}

	return &res.out, nil
}

// List は、プロジェクトの削除していない動画を作った順に、再生した範囲と、作成の依頼が失敗しているかと、枝を閉じているかと、
// 画面の画像の名前を付けて返す
// （設計書の「記録を読み取る」の op=map と、ui.md の「ツリー」の失敗した作成の帯）。
func (uc *VideoUsecase) List(ctx context.Context, in ListVideoInput) (*VideoListOutput, error) {
	projectID, err := project.ParseID(in.ProjectID)
	if err != nil {
		return nil, err
	}

	p, err := uc.projects.FindByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	videos, err := uc.videos.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list videos: %w", err)
	}

	ranges, err := uc.ranges.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list watched ranges: %w", err)
	}

	failedIDs, err := uc.videos.ListFailedIDs(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list failed videos: %w", err)
	}

	branches, err := uc.branches.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list collapsed branches: %w", err)
	}

	youTube, err := uc.youTubeStates(ctx, projectID, videos)
	if err != nil {
		return nil, err
	}

	collapsed := make(map[video.ID]bool, len(branches))
	for _, b := range branches {
		collapsed[b.VideoID()] = true
	}

	failed := make(map[video.ID]bool, len(failedIDs))
	for _, id := range failedIDs {
		failed[id] = true
	}

	watched := make(map[video.ID][]WatchedRangeOutput, len(videos))
	for _, r := range ranges {
		watched[r.VideoID()] = append(watched[r.VideoID()], WatchedRangeOutput{StartMs: r.StartMs(), EndMs: r.EndMs()})
	}

	out := &VideoListOutput{Items: make([]VideoOutput, 0, len(videos))}
	for _, v := range videos {
		item := newVideoOutput(v)
		item.Folder = videoFolder(v, p)
		item.Watched = watched[v.ID()]
		item.Failed = v.State() == video.StateMaking && failed[v.ID()]
		item.Collapsed = collapsed[v.ID()]
		item.YouTubeVideoID = youTube[v.ID()].videoID
		item.Reflect = youTube[v.ID()].reflect
		out.Items = append(out.Items, item)
	}

	uc.listImages(ctx, p, videos, out.Items)

	return out, nil
}

// youTubeState は、完了の動画1本の YouTube での状態。videoID は今の内容の版を埋め込める YouTube の動画の ID で、無ければ空。
// reflect は、公開中か反映中のプロジェクトで、今の内容の版を埋め込めず次の反映で載る動画の理由で、それ以外は空。
type youTubeState struct {
	videoID string
	reflect string
}

// reflectTargets は、プロジェクトが公開中か反映中なら、次の「反映する」で載せる動画（範囲に入る完了の動画）の集まりを返す。
// 公開していない・公開をやめている間とやめた後は空にする（非公開にする依頼が済むまで限定公開の行が残っても、反映では見られない）。
func (uc *VideoUsecase) reflectTargets(
	ctx context.Context, projectID project.ID, videos []*video.Video,
) (map[video.ID]bool, error) {
	targets := map[video.ID]bool{}

	pub, err := uc.publications.FindByProject(ctx, projectID)
	if errors.Is(err, publication.ErrNotFound) {
		return targets, nil
	}

	if err != nil {
		return nil, fmt.Errorf("find publication: %w", err)
	}

	if pub.State() != publication.StatePublished && pub.State() != publication.StateUpdating {
		return targets, nil
	}

	for _, v := range pub.Targets(videos) {
		targets[v.ID()] = true
	}

	return targets, nil
}

// 次の反映で載る動画の理由（VideoOutput.Reflect）。ReflectFixed は前の内容の版を上げた後に手直しした動画、ReflectNew はまだ
// 上げていない動画（最後の反映の後にできた動画）。
const (
	ReflectFixed = "fixed"
	ReflectNew   = "new"
)

// reflectReason は、次の反映で載る動画 v の理由を、上げた今の行 u（無ければ nil）から決める。
func reflectReason(u *youtubeupload.YouTubeUpload, v *video.Video) string {
	if u != nil && u.ContentRevision() < v.ContentRevision() {
		return ReflectFixed
	}

	return ReflectNew
}

// youTubeStates は、videos のうち完了の動画ごとの、YouTube での状態を返す。埋め込むのは今の行が限定公開で、上げた内容の版が
// 動画の今の内容の版と等しいものだけ（設計書の「動画を再生し再生した範囲を記録する」の1）。埋め込めずに次の反映で載る動画
// （公開中に手直しした動画と、最後の反映の後にできた動画）に理由を付ける（人が決めた（2026-12-12、#306 の質問で答えた））。
func (uc *VideoUsecase) youTubeStates(
	ctx context.Context, projectID project.ID, videos []*video.Video,
) (map[video.ID]youTubeState, error) {
	uploads, err := uc.uploads.ListCurrentByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list youtube uploads: %w", err)
	}

	current := make(map[video.ID]*youtubeupload.YouTubeUpload, len(uploads))
	for _, u := range uploads {
		current[u.VideoID()] = u
	}

	targets, err := uc.reflectTargets(ctx, projectID, videos)
	if err != nil {
		return nil, err
	}

	out := make(map[video.ID]youTubeState, len(videos))

	for _, v := range videos {
		if v.State() != video.StateReady {
			continue
		}

		var st youTubeState
		if u, ok := current[v.ID()]; ok && u.Embeddable(v) {
			st.videoID = u.ID().String()
		}

		if st.videoID == "" && targets[v.ID()] {
			st.reflect = reflectReason(current[v.ID()], v)
		}

		out[v.ID()] = st
	}

	return out, nil
}

// findDeletion は、削除する動画と、一緒に消える子孫と、それらの依頼を読み、削除できるかを確かめる。
// 動画が無いか削除済みなら video.ErrNotFound を、完了でなければ今の状態を付けた *StateConflictError を返す（作成中の動画は依頼の取り消しで消す）。
// 動画か子孫に待ち・作成中・取り消し中の依頼があれば、動画の今の状態を付けた *StateConflictError を返す
// （画面は「先に依頼を取り消してください」と示す）。
func (uc *VideoUsecase) findDeletion(ctx context.Context, id video.ID) (*deletion, error) {
	target, err := uc.videos.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find video: %w", err)
	}

	if target.State() == video.StateDeleted {
		return nil, video.ErrNotFound
	}

	if target.State() != video.StateReady {
		return nil, &StateConflictError{CurrentState: string(target.State())}
	}

	descendants, err := uc.deletions.ListDescendants(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list descendant videos: %w", err)
	}

	ids := []video.ID{id}
	for _, v := range descendants {
		ids = append(ids, v.ID())
	}

	reqs, err := uc.requests.ListOpenByVideos(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list open requests: %w", err)
	}

	for _, r := range reqs {
		if r.State().IsActive() {
			return nil, &StateConflictError{CurrentState: string(target.State())}
		}
	}

	return &deletion{target: target, descendants: descendants, requests: reqs}, nil
}

// deleteGroup は、作成に失敗した子孫を片付けてから、対象と完了の子孫に同じ削除のまとまりの ID と削除の印を付ける。
func (uc *VideoUsecase) deleteGroup(ctx context.Context, d *deletion) (deleteResult, error) {
	res := deleteResult{projectID: d.target.ProjectID().String()}

	failed := d.failedDescendants()
	if len(failed) > 0 {
		var err error

		res.canceled, res.folders, err = uc.discardFailed(ctx, d, failed)
		if err != nil {
			return deleteResult{}, err
		}
	}

	group := video.NewDeleteGroupID()
	res.out.DeleteGroupID = group.String()

	for _, v := range d.readyVideos() {
		if err := v.Delete(group, uc.now()); err != nil {
			return deleteResult{}, &StateConflictError{CurrentState: string(v.State())}
		}

		if err := uc.deletions.Delete(ctx, v); err != nil {
			return deleteResult{}, fmt.Errorf("delete video: %w", err)
		}

		res.out.DeletedCount++
	}

	return res, nil
}

// discardFailed は、作成に失敗した子孫 failed の依頼を取り消し済みにし、作成中の行を消す（遷移「failed → canceled（失敗をやめる）」）。
// 取り消した依頼の ID と、確定の後に消す作りかけのフォルダの絶対パスを返す。完了の動画の失敗した依頼（書き出しなど）は変えない。
func (uc *VideoUsecase) discardFailed(
	ctx context.Context,
	d *deletion,
	failed []*video.Video,
) ([]request.ID, []string, error) {
	p, err := uc.projects.FindByID(ctx, d.target.ProjectID())
	if err != nil {
		return nil, nil, fmt.Errorf("find project: %w", err)
	}

	canceled := make([]request.ID, 0, len(failed))

	for _, r := range d.requestsOf(failed) {
		if err = r.Cancel(uc.now()); err != nil {
			return nil, nil, &StateConflictError{CurrentState: string(r.State())}
		}

		if err = uc.requests.UpdateState(ctx, r); err != nil {
			return nil, nil, fmt.Errorf("cancel failed request: %w", err)
		}

		canceled = append(canceled, r.ID())
	}

	folders := make([]string, 0, len(failed))

	for _, v := range failed {
		if err = uc.videos.DeleteMaking(ctx, v.ID()); err != nil {
			return nil, nil, fmt.Errorf("delete making video: %w", err)
		}

		folders = append(folders, videoFolder(v, p))
	}

	return canceled, folders, nil
}

// videoFolder は、動画のフォルダの絶対パスを返す。
func videoFolder(v *video.Video, p *project.Project) string {
	return filepath.Join(p.FolderPath(), filepath.FromSlash(v.FolderName()))
}

// newVideoOutput は、動画を Output にする。Folder・Watched・Failed・Collapsed は使う側が入れる。
func newVideoOutput(v *video.Video) VideoOutput {
	out := VideoOutput{
		ID:            v.ID().String(),
		Title:         v.Title(),
		State:         string(v.State()),
		DurationMs:    v.DurationMs(),
		NeedsCutCheck: v.NeedsCutCheck(),
		Revision:      v.Revision(),

		ContentRevision: v.ContentRevision(),
	}

	if cut, ok := v.Cut(); ok {
		out.ParentVideoID = cut.ParentID.String()
		out.CutTimeMs = cut.TimeMs
		out.Term = cut.Term
	}

	return out
}
