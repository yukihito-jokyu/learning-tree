package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// errCursorStuck は、続きの位置が前と同じで、読み終わらない答え。
var errCursorStuck = errors.New("usecase: next cursor did not advance")

// forgetIfUnauthorized は、PC への操作が鍵を断られた（device.ErrUnauthorized）なら、保管から鍵を消す（mobile-implement の rules 3）。
// err をそのまま返す。消せなければ、そのエラーも合わせて返す。
func forgetIfUnauthorized(ctx context.Context, store DeviceStore, err error) error {
	if !errors.Is(err, device.ErrUnauthorized) {
		return err
	}

	if deleteErr := store.Delete(ctx); deleteErr != nil {
		return errors.Join(err, fmt.Errorf("delete device: %w", deleteErr))
	}

	return err
}

// readAllPages は、PC の一覧を、続きの位置が無くなるまで page で読み、全てをつなげて返す
// （設計書の「記録を読み取る」の最大サイズ。取り次ぎを通す一覧は100件ずつ）。
func readAllPages[T any](page func(cursor string) ([]T, string, error)) ([]T, error) {
	var all []T

	cursor := ""

	for {
		items, next, err := page(cursor)
		if err != nil {
			return nil, err
		}

		all = append(all, items...)

		if next == "" {
			return all, nil
		}

		if next == cursor {
			return nil, fmt.Errorf("%w: %w", errCursorStuck, ErrRelayUnavailable)
		}

		cursor = next
	}
}
