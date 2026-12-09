package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/domain/device"
)

// maxOpPages は、一覧を読むページ数の上限（100件ずつで1万件。上限と ID の重なりの除きは見直しの案のまま、人が決めた（2026-12-09、PR #260 の質問で答えた））。
const maxOpPages = 100

// errCursorStuck は、続きの位置が前と同じで、読み終わらない答え。errTooManyPages は、上限のページ数を読んでも終わらない答え。
var (
	errCursorStuck  = errors.New("usecase: next cursor did not advance")
	errTooManyPages = errors.New("usecase: too many pages")
)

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
// （設計書の「記録を読み取る」の最大サイズ。取り次ぎを通す一覧は100件ずつ）。読む間に PC の記録が増えると、位置で切る続きに
// 同じものが2回来るので、idOf の ID が前に出たものは捨てる。読むのは maxOpPages ページまでで、続きの位置が進まないか、
// 上限を超えても終わらなければ、取り次ぎ役が正しく答えないものとする。
func readAllPages[T any](page func(cursor string) ([]T, string, error), idOf func(T) string) ([]T, error) {
	var all []T

	seen := map[string]bool{}
	cursor := ""

	for range maxOpPages {
		items, next, err := page(cursor)
		if err != nil {
			return nil, err
		}

		for _, item := range items {
			id := idOf(item)
			if seen[id] {
				continue
			}

			seen[id] = true

			all = append(all, item)
		}

		if next == "" {
			return all, nil
		}

		if next == cursor {
			return nil, fmt.Errorf("%w: %w", errCursorStuck, ErrRelayUnavailable)
		}

		cursor = next
	}

	return nil, fmt.Errorf("%w: %w", errTooManyPages, ErrRelayUnavailable)
}
