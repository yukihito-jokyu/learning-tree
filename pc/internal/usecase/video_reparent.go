package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
)

// ReparentVideoInput は、派生の切り出し元を付け替えるときの入力（設計書の「切り出し元を付け替える」）。
// ParentVideoID と CutTimeMs は新しい切り出し元と時刻（ミリ秒。設計書の new_parent_video_id と new_cut_time_ms）。ExpectedRevision は画面が持っている版。
type ReparentVideoInput struct {
	VideoID          string
	ParentVideoID    string
	CutTimeMs        int64
	ExpectedRevision int64
}

// Reparent は、派生の切り出し元を別の動画か別の時刻に付け替える（設計書の「切り出し元を付け替える」）。
// 検査は設計書の検査順のとおり、ID の形と時刻の上限（入力だけで決まるもの）、対象が派生で完了か、新しい切り出し元が
// 同じプロジェクトで完了か、自分自身でないか、循環しないか、時刻が新しい切り出し元の長さ未満か、版、の順にする。
// 対象か新しい切り出し元が無いか削除済みなら video.ErrNotFound（新しい切り出し元が別のプロジェクトの動画のときも同じ）、
// 対象が元の動画なら video.ErrInvalidVideoID、完了でなければ今の状態を付けた *StateConflictError、
// 新しい切り出し元が自分自身か子孫なら ErrCycle を返し、何も変えない。
// 画面は答えでマップを読み直すので、知らせ（map_changed）は出さない（Rename と同じ。rules 4.4）。
func (uc *VideoUsecase) Reparent(ctx context.Context, in ReparentVideoInput) (*VideoOutput, error) {
	id, err := video.ParseID(in.VideoID)
	if err != nil {
		return nil, err
	}

	parentID, err := video.ParseID(in.ParentVideoID)
	if err != nil {
		return nil, video.ErrInvalidParentVideoID
	}

	if err = video.ValidateCutTimeMs(in.CutTimeMs); err != nil {
		return nil, err
	}

	var out VideoOutput

	err = uc.tx.Do(ctx, func(ctx context.Context) error {
		v, parent, txErr := uc.findReparent(ctx, id, parentID)
		if txErr != nil {
			return txErr
		}

		if txErr = parent.CheckCuttable(in.CutTimeMs); txErr != nil {
			return txErr
		}

		if v.Revision() != in.ExpectedRevision {
			return ErrRevisionConflict
		}

		if txErr = v.Reparent(parent, in.CutTimeMs, uc.now()); txErr != nil {
			return txErr
		}

		if txErr = uc.reparents.Reparent(ctx, v); txErr != nil {
			return fmt.Errorf("reparent video: %w", txErr)
		}

		out = newVideoOutput(v)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

// findReparent は、付け替える派生と新しい切り出し元を読み、時刻と版より前の検査（設計書の検査順の、対象が派生で完了か、
// 新しい切り出し元が同じプロジェクトで完了か、自分自身でないか、循環しないか）をする。
func (uc *VideoUsecase) findReparent(ctx context.Context, id, parentID video.ID) (*video.Video, *video.Video, error) {
	v, err := uc.videos.FindByID(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("find video: %w", err)
	}

	if v.State() == video.StateDeleted {
		return nil, nil, video.ErrNotFound
	}

	if _, derived := v.Cut(); !derived {
		return nil, nil, video.ErrInvalidVideoID
	}

	if v.State() != video.StateReady {
		return nil, nil, &StateConflictError{CurrentState: string(v.State())}
	}

	parent, err := uc.videos.FindByID(ctx, parentID)
	if err != nil {
		return nil, nil, fmt.Errorf("find new parent video: %w", err)
	}

	if parent.State() == video.StateDeleted || parent.ProjectID() != v.ProjectID() {
		return nil, nil, video.ErrNotFound
	}

	if parent.State() != video.StateReady {
		return nil, nil, &StateConflictError{CurrentState: string(parent.State())}
	}

	if err = uc.checkNotDescendant(ctx, v.ID(), parent); err != nil {
		return nil, nil, err
	}

	return v, parent, nil
}

// checkNotDescendant は、新しい切り出し元 parent から切り出し元を親へたどり、id の動画（付け替える派生）に行き着いたら
// ErrCycle を返す（設計書の「切り出し元を付け替える」の3）。parent が id の動画のときも ErrCycle を返す。
// 削除済みの動画もたどる（元に戻した派生の親が削除済みのままのことがあるため）。一度たどった動画にまた着いたら
// （記録が壊れて循環しているとき）止め、たどる回数を動画の本数までにする。
func (uc *VideoUsecase) checkNotDescendant(ctx context.Context, id video.ID, parent *video.Video) error {
	visited := map[video.ID]bool{}

	for cur := parent; !visited[cur.ID()]; {
		if cur.ID() == id {
			return ErrCycle
		}

		visited[cur.ID()] = true

		cut, derived := cur.Cut()
		if !derived {
			return nil
		}

		next, err := uc.videos.FindByID(ctx, cut.ParentID)
		if errors.Is(err, video.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("find ancestor video: %w", err)
		}

		cur = next
	}

	return nil
}
