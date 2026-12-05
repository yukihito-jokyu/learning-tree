package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/folderdeletion"
)

// FolderDeletionUsecase は、記録を消した後にまだ消していないフォルダの操作。
type FolderDeletionUsecase struct {
	folders   FolderClient
	deletions FolderDeletionRepository
}

// NewFolderDeletionUsecase は FolderDeletionUsecase を作る。
func NewFolderDeletionUsecase(folders FolderClient, deletions FolderDeletionRepository) *FolderDeletionUsecase {
	return &FolderDeletionUsecase{folders: folders, deletions: deletions}
}

// Retry は、後で消すと記録したフォルダを1つずつ消し直す。起動のときに1回呼ぶ
// （設計書の回復「プロジェクトの削除で、記録を消した後、フォルダを消す前に止まった」）。
// 消せなかったフォルダは回数を1増やして残し、次の起動で再び消す。消せなかった理由はまとめて返す。
// パスがプロジェクトのフォルダの形でない行（folderdeletion.Reconstruct が弾く行）は、消さずに回数を1増やして残し、
// 理由（folderdeletion.ErrInvalidPath）を返す。起動のログに出し、人が記録を確かめられるようにする。
func (uc *FolderDeletionUsecase) Retry(ctx context.Context) error {
	records, err := uc.deletions.List(ctx)
	if err != nil {
		return fmt.Errorf("list folder deletions: %w", err)
	}

	errs := make([]error, 0, len(records))
	for _, r := range records {
		d, err := folderdeletion.Reconstruct(r)
		if err != nil {
			errs = append(
				errs,
				recordFailure(ctx, uc.deletions, r.Path, fmt.Errorf("check folder deletion %q: %w", r.Path, err)),
			)

			continue
		}

		errs = append(errs, removeFolder(ctx, uc.folders, uc.deletions, d))
	}

	return errors.Join(errs...)
}

// removeFolder は、d のフォルダを中身ごと消し、消せたら行を消す。消せなければ回数を1増やして行を残す。
// 行を消せなかったときも、次の起動で無いフォルダを消すことになり（RemoveAll は無いフォルダで失敗しない）、そこで行が消える。
func removeFolder(
	ctx context.Context,
	folders FolderClient,
	deletions FolderDeletionRepository,
	d *folderdeletion.FolderDeletion,
) error {
	if err := folders.RemoveAll(ctx, d.Path()); err != nil {
		return recordFailure(ctx, deletions, d.Path(), fmt.Errorf("retry folder deletion: %w", err))
	}

	if err := deletions.Delete(ctx, d.Path()); err != nil {
		return fmt.Errorf("delete folder deletion: %w", err)
	}

	return nil
}

// recordFailure は、path の行の消せなかった回数を1増やし、cause を返す。増やせなければ、その失敗も合わせて返す。
func recordFailure(ctx context.Context, deletions FolderDeletionRepository, path string, cause error) error {
	if err := deletions.RecordFailure(ctx, path); err != nil {
		return errors.Join(cause, fmt.Errorf("record folder deletion failure: %w", err))
	}

	return cause
}
