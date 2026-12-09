package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/relaycredential"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeupload"
)

// PublishPublicationInput は、公開する・反映するの入力（公開の設計の「公開する・反映する」の project_id・scope・root_video_ids・
// viewer・new_passphrase）。
type PublishPublicationInput struct {
	ProjectID    string
	Scope        string
	RootVideoIDs []string
	Viewer       string
	// RenewPassphrase は new_passphrase で、true なら合言葉を新しく作る
	RenewPassphrase bool
}

// PublishPublicationOutput は、公開の処理を始めた結果（started の run_id・request_count・passphrase）。
// Passphrase は新しく作った合言葉で、作らなかったときは空。PC も保存しないので、画面で1度だけ示す。
type PublishPublicationOutput struct {
	RunID        string
	RequestCount int
	Passphrase   string
}

// PublicationOutput は、Web公開の管理に出すプロジェクトごとの公開（公開の設計の画面「Web公開の管理」の項目）。
// PageURL は公開リンクで、取り次ぎ役をまだ配備していないか、まだ公開していなければ空。LastReflectedAt は反映していなければゼロ。
// PendingCount は、範囲に入る完了の動画のうち、まだ載っていない（反映した後に足したか、中身か題を変えた）本数。
// StopStalled は、公開をやめている run に取り消しか失敗の依頼があり、「公開をやめる」でやり直さないとやめ終えないか。
type PublicationOutput struct {
	ProjectID       string
	ProjectName     string
	State           string
	Scope           string
	RootVideoIDs    []string
	Viewer          string
	HasPassphrase   bool
	PageURL         string
	LastReflectedAt time.Time
	PendingCount    int
	StopStalled     bool
}

// PublicationListOutput は、全てのプロジェクトの公開の一覧。
type PublicationListOutput struct {
	Items []PublicationOutput
}

// PublicationRecords は、PublicationUsecase が読み書きする記録。
type PublicationRecords struct {
	Publications PublicationRepository
	Requests     PublishRequestRepository
	Projects     ProjectRepository
	Videos       VideoRepository
	Uploads      YouTubeUploadRepository
}

// PublicationClients は、PublicationUsecase が呼ぶ外とのつなぎと処理役。
// YouTube はアカウントの許可があるかを、Relay は公開リンクの住所を読むのに使う。Queue と Publisher は、依頼を足した後に
// 作成の処理役と公開の処理役を起こす。
type PublicationClients struct {
	YouTube   YouTubeCredentialFinder
	Relay     PublicMapCredentials
	Queue     QueueWaker
	Publisher PublicationWaker
	Notifier  PublicationNotifier
}

// PublicationUsecase は、プロジェクトの公開の操作（公開の設計の「公開する・反映する・公開をやめる」）。公開をやめるは
// publication_unpublish.go にある。
type PublicationUsecase struct {
	records PublicationRecords
	clients PublicationClients
	tx      TxManager
	now     func() time.Time
}

// NewPublicationUsecase は PublicationUsecase を作る。
func NewPublicationUsecase(records PublicationRecords, clients PublicationClients, tx TxManager) *PublicationUsecase {
	return &PublicationUsecase{records: records, clients: clients, tx: tx, now: time.Now}
}

// List は、全てのプロジェクトの公開を、プロジェクトの一覧の順に返す。まだ公開の設定が無いプロジェクトは、公開していない
// 既定の設定（範囲は全て、見られる人はリンクを知っている人）で返す。
func (uc *PublicationUsecase) List(ctx context.Context) (*PublicationListOutput, error) {
	projects, err := uc.records.Projects.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	pubs, err := uc.records.Publications.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list publications: %w", err)
	}

	byProject := make(map[project.ID]*publication.Publication, len(pubs))
	for _, p := range pubs {
		byProject[p.ProjectID()] = p
	}

	// 取り次ぎ役をまだ配備していないか読めなければ、公開リンクを出さない
	cred, err := uc.clients.Relay.FindRelay(ctx)
	if err != nil {
		cred = nil
	}

	items := make([]PublicationOutput, 0, len(projects))

	for _, proj := range projects {
		pub, err := uc.ensure(ctx, proj.ID(), byProject[proj.ID()])
		if err != nil {
			return nil, err
		}

		item, err := uc.output(ctx, proj, pub, cred)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return &PublicationListOutput{Items: items}, nil
}

// Publish は公開の処理を始める（公開の設計の「公開する・反映する」）。検査順は、範囲と見る人、YouTube のアカウントの許可、
// 公開の状態の順にする。公開していなければ公開し（準備中へ）、公開中なら反映する（反映中へ）。準備中か反映中では、今の run の
// 依頼に取り消されたものがあるときだけ、新しい run で足りない依頼を作り直す（状態は変えない）。
// 載せる動画ごとに、今の内容の版を限定公開で上げていなければ YouTube に上げる依頼を作り、run の依頼にする。前の run の続きの
// 依頼（待ち・作成中・取り消し中・失敗）は新しい run の依頼にして、同じ動画の依頼を重ねない。
func (uc *PublicationUsecase) Publish(
	ctx context.Context, in PublishPublicationInput,
) (*PublishPublicationOutput, error) {
	id, start, err := parsePublish(in)
	if err != nil {
		return nil, err
	}

	if _, err = uc.clients.YouTube.FindYouTubeAccount(ctx); err != nil {
		if errors.Is(err, youtubeaccount.ErrNotFound) {
			return nil, ErrYouTubeNotConnected
		}

		return nil, fmt.Errorf("find youtube account: %w", err)
	}

	var out PublishPublicationOutput

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		started, startErr := uc.start(ctx, id, start)
		if startErr != nil {
			return startErr
		}

		pub := started.pub

		save := uc.records.Publications.Update
		if started.created {
			save = uc.records.Publications.Create
		}

		if saveErr := save(ctx, pub); saveErr != nil {
			return fmt.Errorf("save publication: %w", saveErr)
		}

		count, enqueueErr := uc.enqueueUploads(ctx, pub)
		if enqueueErr != nil {
			return enqueueErr
		}

		out = PublishPublicationOutput{RunID: pub.RunID().String(), RequestCount: count, Passphrase: started.plain}

		return nil
	})
	if err != nil {
		return nil, err
	}

	uc.clients.Queue.Wake()
	uc.clients.Publisher.Advance()
	uc.clients.Notifier.PublicationChanged(ctx, id.String())

	return &out, nil
}

// startedPublication は、公開の処理を始めた公開。created は行をまだ作っていないこと、plain は新しく作った合言葉（作らなければ空）。
type startedPublication struct {
	pub     *publication.Publication
	created bool
	plain   string
}

// ensure は、まだ公開の設定が無いプロジェクト id に、公開していない公開の設定の行を作って返す（slug をここで決め、初めて公開する
// 前から確かめの画面に公開リンクを出すため。人が決めた（2026-12-09、PR #253 の質問で答えた））。pub があればそのまま返す。同時に「公開する」が
// 行を作っていて加えられなければ、その行を読み直す。
func (uc *PublicationUsecase) ensure(
	ctx context.Context, id project.ID, pub *publication.Publication,
) (*publication.Publication, error) {
	if pub != nil {
		return pub, nil
	}

	pub = publication.New(id)

	createErr := uc.records.Publications.Create(ctx, pub)
	if createErr == nil {
		return pub, nil
	}

	found, err := uc.records.Publications.FindByProject(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("create publication: %w", errors.Join(createErr, err))
	}

	return found, nil
}

// start は、プロジェクトの公開を読み（無ければ作り）、公開の処理を始める。
// 範囲が選んだ元の動画なら、全てがこのプロジェクトの削除していない元の動画でなければ ErrInvalidRootVideoIDs を返す。
func (uc *PublicationUsecase) start(
	ctx context.Context, id project.ID, in publication.Start,
) (startedPublication, error) {
	if _, err := uc.records.Projects.FindByID(ctx, id); err != nil {
		return startedPublication{}, fmt.Errorf("find project: %w", err)
	}

	pub, err := uc.records.Publications.FindByProject(ctx, id)

	created := errors.Is(err, publication.ErrNotFound)
	if created {
		pub = publication.New(id)
	} else if err != nil {
		return startedPublication{}, fmt.Errorf("find publication: %w", err)
	}

	if pub.InProgress() {
		// 準備中・反映中に範囲・見られる人・合言葉を変える入力は、始め直さずに断る（黙って捨てない）
		if !pub.SameSettings(in) {
			return startedPublication{}, &StateConflictError{CurrentState: string(pub.State())}
		}

		return startedPublication{pub: pub}, uc.rerun(ctx, pub)
	}

	if err = uc.checkRoots(ctx, id, in); err != nil {
		return startedPublication{}, err
	}

	plain, err := pub.Start(in)
	if errors.Is(err, publication.ErrInvalidTransition) {
		return startedPublication{}, &StateConflictError{CurrentState: string(pub.State())}
	}

	if err != nil {
		return startedPublication{}, fmt.Errorf("start publication: %w", err)
	}

	return startedPublication{pub: pub, created: created, plain: plain}, nil
}

// rerun は、準備中か反映中の公開を、今の run の依頼に取り消されたものがあるときだけ、新しい run にする。
// 無ければ（進んでいる間の再送）STATE_CONFLICT にする。
func (uc *PublicationUsecase) rerun(ctx context.Context, pub *publication.Publication) error {
	states, err := uc.records.Requests.ListStatesByRun(ctx, pub.RunID())
	if err != nil {
		return fmt.Errorf("list request states of run: %w", err)
	}

	if !slices.Contains(states, request.StateCanceled) {
		return &StateConflictError{CurrentState: string(pub.State())}
	}

	return pub.Rerun()
}

func (uc *PublicationUsecase) checkRoots(ctx context.Context, id project.ID, in publication.Start) error {
	if in.Scope != publication.ScopeSelected {
		return nil
	}

	videos, err := uc.records.Videos.ListByProject(ctx, id)
	if err != nil {
		return fmt.Errorf("list videos: %w", err)
	}

	for _, root := range in.Roots {
		i := slices.IndexFunc(videos, func(v *video.Video) bool { return v.ID() == root })
		if i < 0 {
			return publication.ErrInvalidRootVideoIDs
		}

		if _, derived := videos[i].Cut(); derived {
			return publication.ErrInvalidRootVideoIDs
		}
	}

	return nil
}

// enqueueUploads は、載せる動画のうち、続きの依頼が無い動画に、YouTube に上げる依頼か設定を変える依頼を作成キューの最後に足し、
// 足した本数を返す（公開の設計の「公開する・反映する・公開をやめる」の3・7）。
func (uc *PublicationUsecase) enqueueUploads(ctx context.Context, pub *publication.Publication) (int, error) {
	videos, err := uc.records.Videos.ListByProject(ctx, pub.ProjectID())
	if err != nil {
		return 0, fmt.Errorf("list videos: %w", err)
	}

	targets := pub.Targets(videos)
	targetIDs := make([]video.ID, 0, len(targets))

	for _, v := range targets {
		targetIDs = append(targetIDs, v.ID())
	}

	// 前の run の続きの依頼は、載せる動画のものだけを新しい run に移す
	adopted, err := uc.records.Requests.AdoptOpenYouTubeRequests(ctx, pub.ProjectID(), pub.RunID(), targetIDs)
	if err != nil {
		return 0, fmt.Errorf("adopt open youtube requests: %w", err)
	}

	plan, err := uc.youtubePlan(ctx, pub.ProjectID(), targetIDs)
	if err != nil {
		return 0, err
	}

	position, err := uc.records.Requests.MaxQueuePosition(ctx)
	if err != nil {
		return 0, fmt.Errorf("max queue position: %w", err)
	}

	count := 0

	for _, v := range targets {
		if slices.Contains(adopted, v.ID()) {
			continue
		}

		r, ok, err := uc.requestFor(ctx, plan, v, position+1)
		if err != nil {
			return 0, err
		}

		if !ok {
			continue
		}

		if err := uc.records.Requests.CreateInRun(ctx, r, pub.RunID()); err != nil {
			return 0, fmt.Errorf("create youtube request: %w", err)
		}

		position++
		count++
	}

	return count, nil
}

// requestFor は、動画 v の待ちか失敗の非公開にする依頼を取り消してから、v に入れる依頼を待ちの並び position で作る。
func (uc *PublicationUsecase) requestFor(
	ctx context.Context, plan youtubePlan, v *video.Video, position int64,
) (*request.Request, bool, error) {
	if err := uc.cancelHides(ctx, plan, v); err != nil {
		return nil, false, err
	}

	return plan.request(v, position, uc.now())
}

// cancelHides は、範囲に戻した動画 v の今のアップロードを非公開にする、待ちか失敗の依頼を取り消す（呼び手のトランザクションの中で
// 呼ぶ）。待ちの並びを変えられたり、失敗を後から「もう一度」されたりして、公開ページに載せた動画が非公開にならないように
// （人が決めた（2026-12-09、PR #253 の質問で答えた））。作成中の依頼は取り消せないので残し、change が限定公開に戻す。
func (uc *PublicationUsecase) cancelHides(ctx context.Context, plan youtubePlan, v *video.Video) error {
	u, ok := plan.currentUpload(v)
	if !ok {
		return nil
	}

	for _, r := range plan.open {
		cancelable := r.State() == request.StateWaiting || r.State() == request.StateFailed
		if !hides(r, u) || !cancelable {
			continue
		}

		if err := r.Cancel(uc.now()); err != nil {
			return fmt.Errorf("cancel youtube hide request: %w", err)
		}

		if err := uc.records.Requests.UpdateState(ctx, r); err != nil {
			return fmt.Errorf("save canceled youtube hide request: %w", err)
		}
	}

	return nil
}

// youtubePlan は、載せる動画 targetIDs に入れる依頼を決めるのに使う記録を読む。
func (uc *PublicationUsecase) youtubePlan(
	ctx context.Context, id project.ID, targetIDs []video.ID,
) (youtubePlan, error) {
	uploads, err := uc.records.Uploads.ListCurrentByProject(ctx, id)
	if err != nil {
		return youtubePlan{}, fmt.Errorf("list youtube uploads: %w", err)
	}

	open, err := uc.records.Requests.ListOpenByVideos(ctx, targetIDs)
	if err != nil {
		return youtubePlan{}, fmt.Errorf("list open requests: %w", err)
	}

	return youtubePlan{uploads: uploads, open: open}, nil
}

// output は、プロジェクト proj の公開 pub（まだ無ければ nil）を画面に出す形にする。cred は取り次ぎ役の資格情報で、無ければ nil。
func (uc *PublicationUsecase) output(
	ctx context.Context, proj *project.Project, pub *publication.Publication, cred *relaycredential.Credential,
) (PublicationOutput, error) {
	pageURL := ""

	if pub == nil {
		pub = publication.New(proj.ID())
	} else if cred != nil {
		pageURL = pageURLOf(cred, pub.Slug())
	}

	videos, err := uc.records.Videos.ListByProject(ctx, proj.ID())
	if err != nil {
		return PublicationOutput{}, fmt.Errorf("list videos: %w", err)
	}

	published, err := uc.records.Publications.ListPublishedVideos(ctx, proj.ID())
	if err != nil {
		return PublicationOutput{}, fmt.Errorf("list published videos: %w", err)
	}

	stalled, err := uc.stopStalled(ctx, pub)
	if err != nil {
		return PublicationOutput{}, err
	}

	roots := make([]string, 0, len(pub.Roots()))
	for _, id := range pub.Roots() {
		roots = append(roots, id.String())
	}

	_, hasPassphrase := pub.Passphrase()

	return PublicationOutput{
		ProjectID:       proj.ID().String(),
		ProjectName:     proj.Name(),
		State:           string(pub.State()),
		Scope:           string(pub.Scope()),
		RootVideoIDs:    roots,
		Viewer:          string(pub.Viewer()),
		HasPassphrase:   hasPassphrase,
		PageURL:         pageURL,
		LastReflectedAt: pub.LastReflectedAt(),
		PendingCount:    pendingCount(pub.Targets(videos), published),
		StopStalled:     stalled,
	}, nil
}

// parsePublish は、入力の形を確かめる（検査順の「範囲と見る人」）。
func parsePublish(in PublishPublicationInput) (project.ID, publication.Start, error) {
	id, err := project.ParseID(in.ProjectID)
	if err != nil {
		return "", publication.Start{}, err
	}

	roots := make([]video.ID, 0, len(in.RootVideoIDs))

	for _, s := range in.RootVideoIDs {
		root, err := video.ParseID(s)
		if err != nil || slices.Contains(roots, root) {
			return "", publication.Start{}, publication.ErrInvalidRootVideoIDs
		}

		roots = append(roots, root)
	}

	start := publication.Start{
		Scope:         publication.Scope(in.Scope),
		Roots:         roots,
		Viewer:        publication.Viewer(in.Viewer),
		NewPassphrase: in.RenewPassphrase,
	}

	if err := publication.ValidateStart(start); err != nil {
		return "", publication.Start{}, err
	}

	return id, start, nil
}

// pendingCount は、targets のうち、最後に反映した一覧 published に無いか、反映したときと内容の版か題が違う本数を返す。
func pendingCount(targets []*video.Video, published []publication.PublishedVideo) int {
	count := 0

	for _, v := range targets {
		if !slices.ContainsFunc(published, func(p publication.PublishedVideo) bool {
			return p.VideoID == v.ID() && p.ContentRevision == v.ContentRevision() &&
				p.Title == youtubeupload.NewTitle(v.Title())
		}) {
			count++
		}
	}

	return count
}

// pageURLOf は、取り次ぎ役の資格情報 cred と slug から公開ページの住所を作る。
func pageURLOf(cred *relaycredential.Credential, slug publication.Slug) string {
	return cred.RelayURL() + slug.PagePath()
}

// youtubePlan は、載せる動画ごとに入れる YouTube の依頼を決めるのに使う記録。uploads はプロジェクトの動画ごとの今のアップロード、
// open は載せる動画の待ち・作成中・取り消し中・失敗の依頼。
type youtubePlan struct {
	uploads []*youtubeupload.YouTubeUpload
	open    []*request.Request
}

// request は、動画 v に入れる依頼を、待ちの並び position で作る。今の内容の版のアップロードが無ければ YouTube に上げる依頼を、
// あれば change が決める設定を変える依頼を作る。入れなくてよければ ok を false にする。
func (p youtubePlan) request(v *video.Video, position int64, now time.Time) (*request.Request, bool, error) {
	u, ok := p.currentUpload(v)
	if !ok {
		r, err := request.NewYouTubeUpload(request.YouTubeUpload{Video: v, QueuePosition: position}, now)

		return r, err == nil, err
	}

	change, ok := p.change(v, u)
	if !ok {
		return nil, false, nil
	}

	r, err := request.NewYouTubeUpdate(request.YouTubeUpdate{
		ProjectID: v.ProjectID(), VideoID: v.ID(), Change: change, QueuePosition: position,
	}, now)

	return r, err == nil, err
}

// change は、今の内容の版を上げ済みの動画 v（アップロード u）に送る設定の変更を決める。
//   - 非公開（公開をやめた後など）か、非公開にする依頼が作成中（範囲から外して反映し、その依頼が動いている間に範囲に戻した）なら、
//     上げ直さずに限定公開に戻す（確かめ方 C022）。公開をやめると最後に反映した一覧が消え、その間に変えた題が分からないので、
//     今の題もそろえる（人が決めた（2026-12-09、PR #253 の質問で答えた））。待ちか失敗の非公開にする依頼は cancelHides が
//     先に取り消している。
//   - 限定公開で、YouTube に送った題と今の題が違えば、題だけを変える（公開の設計の7）。
func (p youtubePlan) change(v *video.Video, u *youtubeupload.YouTubeUpload) (request.YouTubeChange, bool) {
	hiding := slices.ContainsFunc(p.open, func(r *request.Request) bool {
		return hides(r, u) && (r.State() == request.StateRunning || r.State() == request.StateCanceling)
	})
	if u.Privacy() != youtubeupload.PrivacyUnlisted || hiding {
		return request.YouTubeChange{
			YouTubeVideoID: u.ID(), Privacy: youtubeupload.PrivacyUnlisted, Title: v.Title(),
		}, true
	}

	// YouTube に送った題と比べる（反映した題と比べると、反映の前に変えた題を見落とすため。人が決めた（2026-12-09、PR #253 の
	// 質問で答えた））。送った題を記録していなければ変えない
	if u.Title() != "" && u.Title() != youtubeupload.NewTitle(v.Title()) {
		return request.YouTubeChange{YouTubeVideoID: u.ID(), Title: v.Title()}, true
	}

	return request.YouTubeChange{}, false
}

// currentUpload は、動画 v の今の内容の版の今のアップロードを返す。無ければ ok を false にする。
func (p youtubePlan) currentUpload(v *video.Video) (*youtubeupload.YouTubeUpload, bool) {
	i := slices.IndexFunc(p.uploads, func(u *youtubeupload.YouTubeUpload) bool {
		return u.VideoID() == v.ID() && u.Current() && u.ContentRevision() == v.ContentRevision()
	})
	if i < 0 {
		return nil, false
	}

	return p.uploads[i], true
}

// hides は、r がアップロード u を非公開にする YouTube の設定を変える依頼かを返す。
func hides(r *request.Request, u *youtubeupload.YouTubeUpload) bool {
	c := r.YouTubeChange()

	return r.Kind() == request.KindYouTubeUpdate && c.YouTubeVideoID == u.ID() && c.Hides()
}

// stopStalled は、公開をやめている pub の run に、取り消しか失敗の依頼（非公開にする依頼か、移した上げる依頼）があるかを返す。
// 取り消しは元に戻せず、run が全て完了にならないので、「公開をやめる」をもう一度押して作り直すまでやめ終えない（公開の設計の
// 確かめ方 C054。画面はこのときだけ「公開をやめる」を出す。人が決めた（2026-12-09、PR #257 の質問で答えた））。
func (uc *PublicationUsecase) stopStalled(ctx context.Context, pub *publication.Publication) (bool, error) {
	if !pub.Stopping() {
		return false, nil
	}

	inRun, err := uc.records.Requests.ListByRun(ctx, pub.RunID())
	if err != nil {
		return false, fmt.Errorf("list requests of run: %w", err)
	}

	return slices.ContainsFunc(inRun, func(r *request.Request) bool {
		return r.State() == request.StateCanceled || r.State() == request.StateFailed
	}), nil
}
