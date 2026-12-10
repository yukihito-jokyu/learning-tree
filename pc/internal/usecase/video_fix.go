package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// 手直しで読み書きする、動画のフォルダの中のファイル（設計書の「動画の中身を手直しする」の1）。
const (
	fixHTML   = "index.html"
	fixScript = "script.json"
)

// ListFixContentVideoInput は、手直しの中身を読む動画（設計書の「記録を読み取る」の op=fix_content の video_id）。
type ListFixContentVideoInput struct {
	VideoID string
}

// VideoFixElementOutput は、手直しの中身の1つの要素。Kind は text・code・narration のどれか。
type VideoFixElementOutput struct {
	ElementID string
	Kind      string
	Value     string
}

// VideoFixSceneOutput は、手直しの中身の1つの場面。Texts は場面の文字、Narrations はナレーションの文。
type VideoFixSceneOutput struct {
	SceneID    string
	Texts      []VideoFixElementOutput
	Narrations []VideoFixElementOutput
}

// VideoFixContentOutput は、手直しの中身（場面の配列と内容の版）。
type VideoFixContentOutput struct {
	ContentRevision int64
	Scenes          []VideoFixSceneOutput
}

// VideoEditInput は、画面で直した1つの要素（設計書の「手直しを保存する（画面で直す）」の edits の要素）。
type VideoEditInput struct {
	SceneID   string
	Target    string
	ElementID string
	Value     string
}

// UpdateVideoInput は、手直しを保存するときの入力（設計書の「手直しを保存する（画面で直す）」）。DeviceID は、スマホから
// 保存したとき（「スマホの操作を取り次ぐ」の save_fix）だけ入る、送ってきたスマホの ID。
type UpdateVideoInput struct {
	VideoID                 string
	ExpectedContentRevision int64
	Edits                   []VideoEditInput
	DeviceID                string
}

// UpdateVideoOutput は、保存後の内容の版と、ナレーションを直したときの声の作り直しの依頼の ID（文字だけなら空）。
type UpdateVideoOutput struct {
	ContentRevision int64
	RequestID       string
}

// fixTarget は、手直しする動画と、そのフォルダと、今のファイルの中身。
type fixTarget struct {
	video   *video.Video
	project *project.Project
	folder  string
	content *video.Content
	html    []byte
	script  []byte
}

// ListFixContent は、完了の動画の場面ごとの文字とナレーションの文と内容の版を返す（設計書の「動画の中身を手直しする」の1）。
// 削除済みと作成中の動画は無いとする（IF017「記録を読み取る」のエラーは INVALID_INPUT・NOT_FOUND だけ）。
func (uc *VideoUsecase) ListFixContent(
	ctx context.Context,
	in ListFixContentVideoInput,
) (*VideoFixContentOutput, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, err
	}

	t, err := uc.findFixTarget(ctx, id)
	if _, notReady := errors.AsType[*StateConflictError](err); notReady {
		return nil, video.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	scenes := t.content.Scenes()
	out := &VideoFixContentOutput{
		ContentRevision: t.video.ContentRevision(),
		Scenes:          make([]VideoFixSceneOutput, 0, len(scenes)),
	}

	for _, s := range scenes {
		out.Scenes = append(out.Scenes, VideoFixSceneOutput{
			SceneID:    s.ID,
			Texts:      newFixElementOutputs(s.Texts),
			Narrations: newFixElementOutputs(s.Narrations),
		})
	}

	return out, nil
}

// Update は、画面で直した場面の文字とナレーションの文を動画のファイルに書き戻し、内容の版を1増やす
// （設計書の「手直しを保存する（画面で直す）」と「動画の中身を手直しする」の2〜4）。ナレーションを直したときは、
// 同じ保存の中で画面での手直しの反映の依頼を作成キューに入れる。検査は、ID の形・内容の版・直しの形、動画の有無と状態、
// 進行中の依頼が無いか、内容の版、場面と要素の有無とハッシュ、の順にする。保存は1本ずつ行う。
// ファイルは一時ファイルと記録のファイルを通して置き換え、記録を確定できなければ元のファイルに戻す。
// スマホからの保存（DeviceID がある）は、どの検査よりも先に、設定の既定の作成の AI とつながっているかを確かめ、つながって
// いなければ ErrAgentOffline を返す（設計書の「スマホの操作を取り次ぐ」の許可状態と検査順。AI を使わない save_fix の判定に
// 使う AI は app_settings.default_agent）。
func (uc *VideoUsecase) Update(ctx context.Context, in UpdateVideoInput) (*UpdateVideoOutput, error) {
	if in.DeviceID != "" {
		if err := uc.checkDefaultAgent(ctx); err != nil {
			return nil, err
		}
	}

	id, edits, err := parseUpdateVideoInput(in)
	if err != nil {
		return nil, err
	}

	uc.fixing.Lock()
	defer uc.fixing.Unlock()

	t, err := uc.checkFix(ctx, id, in.ExpectedContentRevision, edits)
	if err != nil {
		return nil, err
	}

	html, script, err := t.content.Apply(edits)
	if err != nil {
		return nil, err
	}

	next := in.ExpectedContentRevision + 1
	files := map[string][]byte{fixHTML: html, fixScript: script}

	j := FixJournal{ContentRevision: next, RemakesVoice: narrationEdited(edits)}
	if err = uc.files.WriteFix(ctx, t.folder, files, j); err != nil {
		return nil, fmt.Errorf("write fix: %w", err)
	}

	r, err := uc.saveFix(ctx, id, in.ExpectedContentRevision, j.RemakesVoice)
	if err != nil {
		return nil, errors.Join(err, uc.undoFix(ctx, t))
	}

	// 記録はもう確定したので、記録のファイルを消せなくても保存はできている。残った記録のファイルは、版がもう入っているので
	// 起動の回復が版も依頼も変えずに消す
	//nolint:errcheck // 確定の後の片付けで、失敗しても保存の結果は変わらない（起動の回復が消す）
	_ = uc.files.FinishFix(ctx, t.folder)

	out := &UpdateVideoOutput{ContentRevision: next}

	uc.notifier.MapChanged(ctx, t.video.ProjectID().String())

	if r != nil {
		out.RequestID = r.ID().String()
		uc.notifier.QueueChanged(ctx, out.RequestID)
		uc.waker.Wake()
	}

	return out, nil
}

// Recover は、起動の回復で、画面での手直しの保存の途中で止まった動画を片付ける（回復「画面での手直しの保存で、ファイルを
// 書いている途中に止まった」）。削除していない動画のフォルダに記録のファイルがあれば、置き換えを終え、内容の版が記録より
// 小さければ記録の版にしてから記録のファイルを消す。無ければ残っている一時ファイルを消す。
func (uc *VideoUsecase) Recover(ctx context.Context) error {
	projects, err := uc.projects.List(ctx)
	if err != nil {
		return fmt.Errorf("list projects: %w", err)
	}

	for _, p := range projects {
		videos, listErr := uc.videos.ListByProject(ctx, p.ID())
		if listErr != nil {
			return fmt.Errorf("list videos: %w", listErr)
		}

		for _, v := range videos {
			if v.State() != video.StateReady {
				continue
			}

			if err = uc.recoverFix(ctx, v, videoFolder(v, p)); err != nil {
				return err
			}
		}
	}

	return nil
}

// recoverFix は、1本の動画のフォルダの、手直しの保存の途中を片付ける。
func (uc *VideoUsecase) recoverFix(ctx context.Context, v *video.Video, folder string) error {
	j, found, err := uc.files.RecoverFix(ctx, folder)
	if err != nil {
		return fmt.Errorf("recover fix: %w", err)
	}

	if !found {
		return nil
	}

	changed, err := v.MarkContentFixed(j.ContentRevision, uc.now())
	if err != nil {
		return err
	}

	if changed {
		if err = uc.saveRecoveredFix(ctx, v, j.RemakesVoice); err != nil {
			return err
		}
	}

	if err = uc.files.FinishFix(ctx, folder); err != nil {
		return fmt.Errorf("finish fix: %w", err)
	}

	return nil
}

// saveRecoveredFix は、回復で版を上げた v を1つのトランザクションで保存し、ナレーションの直しなら声の作り直しの依頼も
// 待ちの最後に足す（保存の確定の前に止まったので、依頼はまだ作られていない）。
func (uc *VideoUsecase) saveRecoveredFix(ctx context.Context, v *video.Video, remakesVoice bool) error {
	return uc.tx.Do(ctx, func(ctx context.Context) error {
		if err := uc.fixes.UpdateContent(ctx, v); err != nil {
			return fmt.Errorf("update content revision: %w", err)
		}

		if !remakesVoice {
			return nil
		}

		_, err := uc.queueApplyFix(ctx, v)

		return err
	})
}

// checkDefaultAgent は、設定の既定の作成の AI（無ければ Claude Code）とつながっているかを確かめる。
func (uc *VideoUsecase) checkDefaultAgent(ctx context.Context) error {
	settings, err := uc.settings.List(ctx)
	if err != nil {
		return fmt.Errorf("list app settings: %w", err)
	}

	agent, err := request.ResolveAgent(nil, findSetting(settings, appsetting.KeyDefaultAgent))
	if err != nil {
		return fmt.Errorf("resolve default agent: %w", err)
	}

	if !uc.agents.Connected(agentconnection.Agent(agent)) {
		return ErrAgentOffline
	}

	return nil
}

// parseUpdateVideoInput は、入力だけで決まる検査（ID の形・内容の版・直しの形）をして、動画の ID と直しを返す。
func parseUpdateVideoInput(in UpdateVideoInput) (video.ID, []video.Edit, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return "", nil, err
	}

	if err = video.ValidateExpectedContentRevision(in.ExpectedContentRevision); err != nil {
		return "", nil, err
	}

	if len(in.Edits) == 0 {
		return "", nil, video.ErrInvalidEdits
	}

	edits := make([]video.Edit, 0, len(in.Edits))

	for _, e := range in.Edits {
		edit, editErr := video.NewEdit(e.SceneID, e.Target, e.ElementID, e.Value)
		if editErr != nil {
			return "", nil, editErr
		}

		edits = append(edits, edit)
	}

	return id, edits, nil
}

// checkFix は、動画の有無と状態、進行中の依頼、内容の版、要素のハッシュを確かめ、手直しする動画と今のファイルを返す。
func (uc *VideoUsecase) checkFix(
	ctx context.Context,
	id video.ID,
	expected int64,
	edits []video.Edit,
) (*fixTarget, error) {
	t, err := uc.findFixTarget(ctx, id)
	if err != nil {
		return nil, err
	}

	if err = uc.checkNoOpenRequest(ctx, t.video); err != nil {
		return nil, err
	}

	if err = uc.checkNoLeftBackup(ctx, t); err != nil {
		return nil, err
	}

	if t.video.ContentRevision() != expected || t.content.Stale(edits) {
		return nil, ErrRevisionConflict
	}

	return t, nil
}

// checkNoOpenRequest は、v に待ち・作成中・取り消し中の依頼があれば *StateConflictError を返す（IF037 の許可状態）。
// 失敗した依頼は止めない。
func (uc *VideoUsecase) checkNoOpenRequest(ctx context.Context, v *video.Video) error {
	open, err := uc.requests.ListOpenByVideos(ctx, []video.ID{v.ID()})
	if err != nil {
		return fmt.Errorf("list open requests: %w", err)
	}

	for _, r := range open {
		if r.State() != request.StateFailed {
			return &StateConflictError{CurrentState: string(v.State())}
		}
	}

	return nil
}

// checkNoLeftBackup は、t の動画の、完了していない依頼の写し（.lt-backup/<依頼のID>/）が残っていれば
// *StateConflictError を返す。写しは次の起動で動画のフォルダに戻すので、その前に保存すると直した文が消えるため。
// 完了した依頼の写しは消すだけなので止めない。
func (uc *VideoUsecase) checkNoLeftBackup(ctx context.Context, t *fixTarget) error {
	return checkNoLeftBackup(ctx, uc.files, uc.requests.FindByID, t.project.FolderPath(), t.video.ID())
}

// checkNoLeftBackup は、プロジェクトのフォルダ projectFolder の写しのうち、videoID の動画の完了していない依頼の写しが残っていれば、
// 写しの依頼の状態を付けた *StateConflictError を返す。画面での手直しの保存と、指示での手直しを頼むときに使う
// （写しが残ったまま直すと、次の起動の回復で写しに戻され、直したものが消えるため）。find は依頼を ID で取る。
// 依頼の ID でない名前と、依頼の無い写しは見ない（起動の回復が触らないか消す）。
func checkNoLeftBackup(
	ctx context.Context,
	files VideoFileClient,
	find func(ctx context.Context, id request.ID) (*request.Request, error),
	projectFolder string,
	videoID video.ID,
) error {
	names, err := files.ListBackups(ctx, request.BackupRoot(projectFolder))
	if err != nil {
		return fmt.Errorf("list backups: %w", err)
	}

	for _, name := range names {
		id, parseErr := request.ParseID(name)
		if parseErr != nil {
			continue
		}

		r, findErr := find(ctx, id)
		if errors.Is(findErr, request.ErrNotFound) {
			continue
		}

		if findErr != nil {
			return fmt.Errorf("find backup request: %w", findErr)
		}

		if r.VideoID() == videoID && r.State() != request.StateDone {
			// 進行中の依頼で断るとき（動画の状態を返す）と画面の文を分けるため、写しの依頼の状態を返す
			return &StateConflictError{CurrentState: string(r.State())}
		}
	}

	return nil
}

// findFixTarget は、完了の動画と、そのフォルダの index.html と script.json を読む。削除済みは video.ErrNotFound、
// 完了でなければ *StateConflictError を返す。
func (uc *VideoUsecase) findFixTarget(ctx context.Context, id video.ID) (*fixTarget, error) {
	v, err := uc.videos.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find video: %w", err)
	}

	if v.State() == video.StateDeleted {
		return nil, video.ErrNotFound
	}

	if v.State() != video.StateReady {
		return nil, &StateConflictError{CurrentState: string(v.State())}
	}

	p, err := uc.projects.FindByID(ctx, v.ProjectID())
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	return uc.readFixTarget(ctx, v, p)
}

// readFixTarget は、動画のフォルダの index.html と script.json を読み、手直しの中身にする。
func (uc *VideoUsecase) readFixTarget(ctx context.Context, v *video.Video, p *project.Project) (*fixTarget, error) {
	folder := videoFolder(v, p)

	html, err := uc.files.ReadFile(ctx, folder, fixHTML)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", fixHTML, err)
	}

	script, err := uc.files.ReadFile(ctx, folder, fixScript)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", fixScript, err)
	}

	content, err := video.ParseContent(html, script)
	if err != nil {
		return nil, fmt.Errorf("parse content: %w", err)
	}

	return &fixTarget{video: v, project: p, folder: folder, content: content, html: html, script: script}, nil
}

// saveFix は、1つのトランザクションで、内容の版を expected + 1 にし、narration なら画面での手直しの反映の依頼を作る。
// 作った依頼を返す（文字だけなら nil）。
func (uc *VideoUsecase) saveFix(
	ctx context.Context,
	id video.ID,
	expected int64,
	narration bool,
) (*request.Request, error) {
	var r *request.Request

	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		v, err := uc.videos.FindByID(ctx, id)
		if err != nil {
			return fmt.Errorf("find video: %w", err)
		}

		// ファイルを置き換えている間に進行中の依頼が入っていないかを、確定の時点で確かめ直す（IF037 の許可状態）
		if err = uc.checkNoOpenRequest(ctx, v); err != nil {
			return err
		}

		if v.ContentRevision() != expected {
			return ErrRevisionConflict
		}

		if _, err = v.MarkContentFixed(expected+1, uc.now()); err != nil {
			return &StateConflictError{CurrentState: string(v.State())}
		}

		if err = uc.fixes.UpdateContent(ctx, v); err != nil {
			return fmt.Errorf("update content revision: %w", err)
		}

		if narration {
			r, err = uc.queueApplyFix(ctx, v)
		}

		return err
	})
	if err != nil {
		return nil, err
	}

	return r, nil
}

// queueApplyFix は、v の画面での手直しの反映の依頼を、待ちの最後に足す。
func (uc *VideoUsecase) queueApplyFix(ctx context.Context, v *video.Video) (*request.Request, error) {
	maxPosition, err := uc.exports.MaxQueuePosition(ctx)
	if err != nil {
		return nil, fmt.Errorf("find max queue position: %w", err)
	}

	r, err := request.NewApplyFix(request.ApplyFix{Video: v, QueuePosition: maxPosition + 1}, uc.now())
	if err != nil {
		return nil, fmt.Errorf("new apply fix request: %w", err)
	}

	if err = uc.exports.Create(ctx, r); err != nil {
		return nil, fmt.Errorf("create apply fix request: %w", err)
	}

	return r, nil
}

// undoFix は、記録を確定できなかったときに、置き換えたファイルを元の中身に戻し、記録のファイルを消す
// （設計書の SAVE_FAILED の「記録は呼出し前のままである」）。
func (uc *VideoUsecase) undoFix(ctx context.Context, t *fixTarget) error {
	files := map[string][]byte{fixHTML: t.html, fixScript: t.script}
	j := FixJournal{ContentRevision: t.video.ContentRevision()}

	if err := uc.files.WriteFix(ctx, t.folder, files, j); err != nil {
		return fmt.Errorf("undo fix: %w", err)
	}

	if err := uc.files.FinishFix(ctx, t.folder); err != nil {
		return fmt.Errorf("finish undo fix: %w", err)
	}

	return nil
}

// narrationEdited は、edits にナレーションの文の直しがあるかを返す。
func narrationEdited(edits []video.Edit) bool {
	for _, e := range edits {
		if e.Target() == video.TargetNarration {
			return true
		}
	}

	return false
}

// newFixElementOutputs は、手直しの中身の要素を Output にする。
func newFixElementOutputs(elements []video.Element) []VideoFixElementOutput {
	out := make([]VideoFixElementOutput, 0, len(elements))

	for _, el := range elements {
		out = append(out, VideoFixElementOutput{ElementID: el.ElementID, Kind: string(el.Kind), Value: el.Value})
	}

	return out
}
