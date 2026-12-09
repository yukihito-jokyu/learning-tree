package usecase

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// deriveTarget は、派生を切り出す動画と時刻。cutTimeMs は nil なら切り出し点が無い。
type deriveTarget struct {
	projectID project.ID
	parentID  video.ID
	cutTimeMs *int64
}

// createDerive は、派生の作成の依頼を作る（設計書の「用語と時刻から派生の作成を頼む」）。
// 設計書の検査順（用語 → 切り出し元が ready か → 切り出し点 → テンプレート）のとおりに確かめる。
// 切り出し元は記録を読んで確かめるので、切り出し点とテンプレートの ID の形はその後に見る。
// 次に、切り出し元のデッキの字幕を読む（ファイルの読み取りなので、トランザクションの外で行う）。
// その後に1つのトランザクションの中で、切り出し元をもう一度確かめ、テンプレートを確かめ、作成中の派生と待ちの依頼を足す。
// 切り出し元が無いか、削除済みか、ほかのプロジェクトの動画なら video.ErrNotFound、完了でなければ今の状態を付けた
// *StateConflictError、切り出し点が無いか長さの外なら video.ErrInvalidCutTimeMs を返す。
func (uc *RequestUsecase) createDerive(
	ctx context.Context,
	projectID project.ID,
	in CreateRequestInput,
) (*CreateRequestOutput, error) {
	if err := video.ValidateTerm(in.Term); err != nil {
		return nil, err
	}

	parentID, err := video.ParseID(in.ParentVideoID)
	if err != nil {
		return nil, video.ErrInvalidParentVideoID
	}

	target := deriveTarget{projectID: projectID, parentID: parentID, cutTimeMs: in.CutTimeMs}

	parent, err := uc.findCuttable(ctx, target)
	if err != nil {
		return nil, err
	}

	templateID, err := template.ParseID(in.TemplateID)
	if err != nil {
		return nil, request.ErrInvalidTemplateID
	}

	if err = checkRequestedAgent(in.Agent); err != nil {
		return nil, err
	}

	// テンプレートとモデルは、字幕を読む前にも確かめる。字幕を読めない切り出し元でも、欄の誤りを返すため
	if err = uc.checkDeriveChoices(ctx, templateID, in); err != nil {
		return nil, err
	}

	cues, err := uc.readParentCues(ctx, projectID, parent)
	if err != nil {
		return nil, err
	}

	return uc.saveCreated(ctx, in.source, func(ctx context.Context) (*request.Request, *video.Video, error) {
		return uc.newDeriveCreate(ctx, target, templateID, cues, in)
	})
}

// checkDeriveChoices は、選んだテンプレートが派生用の保存済みかと、作成の AI とモデルが決められるかを確かめる
// （設計書の検査順の、テンプレートの有無と種類と、モデルがそのAIの一覧にあるか）。トランザクションの中でも確かめ直す。
func (uc *RequestUsecase) checkDeriveChoices(ctx context.Context, templateID template.ID, in CreateRequestInput) error {
	t, err := uc.findTemplate(ctx, templateID)
	if err != nil {
		return err
	}

	if err = request.CheckDeriveTemplate(t); err != nil {
		return err
	}

	settings, err := uc.settings.List(ctx)
	if err != nil {
		return fmt.Errorf("list app settings: %w", err)
	}

	_, _, err = uc.resolveAgentModel(settings, in.Agent, in.Model)

	return err
}

// readParentCues は、切り出し元のデッキの字幕を読む。
func (uc *RequestUsecase) readParentCues(
	ctx context.Context,
	projectID project.ID,
	parent *video.Video,
) ([]request.Cue, error) {
	p, err := uc.projects.FindByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	cues, err := uc.cues.Cues(ctx, filepath.Join(p.FolderPath(), filepath.FromSlash(parent.FolderName())))
	if err != nil {
		return nil, fmt.Errorf("read parent cues: %w", err)
	}

	return cues, nil
}

// findCuttable は、target の切り出し元を取り、そのプロジェクトの、切り出せる動画かと、切り出し点を確かめる。
// 切り出し元の有無と状態を先に、切り出し点を後に確かめる（設計書の検査順）。
func (uc *RequestUsecase) findCuttable(ctx context.Context, target deriveTarget) (*video.Video, error) {
	parent, err := uc.videos.FindByID(ctx, target.parentID)
	if errors.Is(err, video.ErrNotFound) {
		return nil, video.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find parent video: %w", err)
	}

	if parent.ProjectID() != target.projectID {
		return nil, video.ErrNotFound
	}

	// 切り出し点が無いときも、先に切り出し元の状態を確かめるため、0 で確かめてから断る
	var cutTimeMs int64
	if target.cutTimeMs != nil {
		cutTimeMs = *target.cutTimeMs
	}

	if err = parent.CheckCuttable(cutTimeMs); err != nil {
		if errors.Is(err, video.ErrInvalidTransition) {
			return nil, &StateConflictError{CurrentState: string(parent.State())}
		}

		return nil, err
	}

	if target.cutTimeMs == nil {
		return nil, video.ErrInvalidCutTimeMs
	}

	if err = video.ValidateCutTimeMs(cutTimeMs); err != nil {
		return nil, err
	}

	return parent, nil
}

// newDeriveCreate は、記録を読んで、作成中の派生と待ちの依頼を作る（まだ保存しない）。
// 字幕を読んだ後に切り出し元が削除されたときのため、切り出し元をもう一度確かめる（設計書の「トランザクションの中の再確認」）。
func (uc *RequestUsecase) newDeriveCreate(
	ctx context.Context,
	target deriveTarget,
	templateID template.ID,
	cues []request.Cue,
	in CreateRequestInput,
) (*request.Request, *video.Video, error) {
	p, err := uc.projects.FindByID(ctx, target.projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("find project: %w", err)
	}

	parent, err := uc.findCuttable(ctx, target)
	if err != nil {
		return nil, nil, err
	}

	t, err := uc.findTemplate(ctx, templateID)
	if err != nil {
		return nil, nil, err
	}

	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list app settings: %w", err)
	}

	// 切り出し元の動画を作ったモデルは引き継がず、元の動画の作成と同じ決め方にする（人が決めた（2026-12-07、issue #95））
	agent, model, err := uc.resolveAgentModel(settings, in.Agent, in.Model)
	if err != nil {
		return nil, nil, err
	}

	maxPosition, err := uc.requests.MaxQueuePosition(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("find max queue position: %w", err)
	}

	now := uc.now()

	v, err := video.NewDerive(parent, *target.cutTimeMs, in.Term, now)
	if err != nil {
		return nil, nil, err
	}

	r, err := request.NewDeriveCreate(request.DeriveCreate{
		Project:        p,
		Video:          v,
		Parent:         parent,
		Template:       t,
		Cues:           cues,
		AddOriginScene: appsetting.AddOriginScene(findSetting(settings, appsetting.KeyAddOriginScene)),
		Agent:          agent,
		Model:          model,
		QueuePosition:  maxPosition + 1,
		Source:         in.source,
	}, now)
	if err != nil {
		return nil, nil, err
	}

	return r, v, nil
}
