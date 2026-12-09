package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// createInstructFix は、指示での手直しの依頼を作る（設計書の「動画の中身を手直しする」の5と、「作成キューに入れる依頼を作る」の
// kind=instruct_fix）。入力だけで決まる検査（動画の ID の形・指示文の文字数・作成の AI）を先にし、作成の AI のモデルを確かめ、
// 対象の動画の有無と状態・進行中の依頼・残った写しを確かめる（写しはファイルの読み取りなので、トランザクションの外で行う）。
// その後に1つのトランザクションの中で、動画と進行中の依頼を確かめ直し、待ちの依頼を足す。動画は作らない。
// 動画が無いか、削除済みか、ほかのプロジェクトの動画なら video.ErrNotFound、完了でなければ動画の状態を付けた
// *StateConflictError、待ち・作成中・取り消し中の依頼があれば動画の状態を付けた *StateConflictError、完了していない依頼の
// 写しが残っていれば写しの依頼の状態を付けた *StateConflictError を返す（IF001 の許可状態と、IF037 の写しの扱いに合わせる）。
func (uc *RequestUsecase) createInstructFix(
	ctx context.Context,
	projectID project.ID,
	in CreateRequestInput,
) (*CreateRequestOutput, error) {
	videoID, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, video.ErrInvalidVideoID
	}

	if err = request.ValidateInstruction(in.Instruction); err != nil {
		return nil, err
	}

	if err = checkRequestedAgent(in.Agent); err != nil {
		return nil, err
	}

	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	if _, _, err = uc.resolveAgentModel(settings, in.Agent, in.Model); err != nil {
		return nil, err
	}

	v, err := uc.findFixable(ctx, projectID, videoID)
	if err != nil {
		return nil, err
	}

	p, err := uc.projects.FindByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}

	if err = checkNoLeftBackup(ctx, uc.files, uc.requests.FindByID, p.FolderPath(), v.ID()); err != nil {
		return nil, err
	}

	return uc.saveCreated(ctx, in.source, func(ctx context.Context) (*request.Request, *video.Video, error) {
		r, buildErr := uc.newInstructFix(ctx, projectID, videoID, in)

		return r, nil, buildErr
	})
}

// newInstructFix は、記録を読んで、指示での手直しの待ちの依頼を作る（まだ保存しない）。写しを確かめた後に動画が削除されたときや、
// ほかの依頼が足されたときのため、動画と進行中の依頼をもう一度確かめる（設計書の「トランザクションの中での再確認」）。
// 作成の AI とモデルは元の動画の作成と同じ決め方にし、直す動画を作ったモデルは引き継がない（人が決めた（2026-12-07、issue #95））。
func (uc *RequestUsecase) newInstructFix(
	ctx context.Context,
	projectID project.ID,
	videoID video.ID,
	in CreateRequestInput,
) (*request.Request, error) {
	v, err := uc.findFixable(ctx, projectID, videoID)
	if err != nil {
		return nil, err
	}

	settings, err := uc.settings.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list app settings: %w", err)
	}

	agent, model, err := uc.resolveAgentModel(settings, in.Agent, in.Model)
	if err != nil {
		return nil, err
	}

	maxPosition, err := uc.requests.MaxQueuePosition(ctx)
	if err != nil {
		return nil, fmt.Errorf("find max queue position: %w", err)
	}

	return request.NewInstructFix(request.InstructFix{
		Video:         v,
		Instruction:   in.Instruction,
		Agent:         agent,
		Model:         model,
		QueuePosition: maxPosition + 1,
		Source:        in.source,
	}, uc.now())
}

// findFixable は、projectID のプロジェクトの、手直しを頼める動画を取る。無いか、削除済みか、ほかのプロジェクトの動画なら
// video.ErrNotFound、完了でないか、待ち・作成中・取り消し中の依頼があれば、動画の状態を付けた *StateConflictError を返す。
// 失敗した依頼は止めない（画面での手直しの保存と同じ。失敗した依頼はキューで取り消すかもう一度試せる）。
func (uc *RequestUsecase) findFixable(ctx context.Context, projectID project.ID, id video.ID) (*video.Video, error) {
	v, err := uc.videos.FindByID(ctx, id)
	if errors.Is(err, video.ErrNotFound) {
		return nil, video.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find video: %w", err)
	}

	if v.ProjectID() != projectID || v.State() == video.StateDeleted {
		return nil, video.ErrNotFound
	}

	if v.State() != video.StateReady {
		return nil, &StateConflictError{CurrentState: string(v.State())}
	}

	open, err := uc.open.ListOpenByVideos(ctx, []video.ID{v.ID()})
	if err != nil {
		return nil, fmt.Errorf("list open requests: %w", err)
	}

	for _, r := range open {
		if r.State() != request.StateFailed {
			return nil, &StateConflictError{CurrentState: string(v.State())}
		}
	}

	return v, nil
}
