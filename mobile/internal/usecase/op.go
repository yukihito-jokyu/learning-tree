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

// sendWithDevice は、つなぎ込みを保管から読み、send で PC へ1つの操作を送る。つないでいなければ device.ErrNotPaired を返し、
// 送らない。鍵を断られたら保管から鍵を消す。what は誤りに付ける操作の名前。
func sendWithDevice[R any](
	ctx context.Context,
	store DeviceStore,
	what string,
	send func(d *device.Device) (*R, error),
) (*R, error) {
	d, err := store.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load device: %w", err)
	}

	res, err := send(d)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, forgetIfUnauthorized(ctx, store, err))
	}

	return res, nil
}

// listItem は、PC の一覧の1件。listID は、続きを読むときに重なりを除く ID。
type listItem interface {
	listID() string
}

func (p ProjectSummary) listID() string  { return p.ID }
func (v VideoSummary) listID() string    { return v.ID }
func (t TemplateSummary) listID() string { return t.ID }
func (r RequestSummary) listID() string  { return r.ID }

// listPage は、PC の一覧の答えの1回分。page は、その回の項目と続きの位置（空なら終わり）を返す。
type listPage[T listItem] interface {
	page() ([]T, string)
}

func (r *ListProjectsResult) page() ([]ProjectSummary, string)   { return r.Items, r.NextCursor }
func (r *ListVideosResult) page() ([]VideoSummary, string)       { return r.Items, r.NextCursor }
func (r *ListTemplatesResult) page() ([]TemplateSummary, string) { return r.Items, r.NextCursor }
func (r *ListQueueResult) page() ([]RequestSummary, string)      { return r.Items, r.NextCursor }

// listAll は、つなぎ込みを保管から読み、read で PC の一覧を続きまで全て読んで（readAllPages）、1件ずつ convert で返す形に
// する。つないでいなければ device.ErrNotPaired を返し、送らない。鍵を断られたら保管から鍵を消す。what は誤りに付ける操作の名前。
func listAll[T listItem, U any](
	ctx context.Context,
	store DeviceStore,
	what string,
	read func(d *device.Device, cursor string) (listPage[T], error),
	convert func(T) U,
) ([]U, error) {
	d, err := store.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load device: %w", err)
	}

	items, err := readAllPages(func(cursor string) ([]T, string, error) {
		res, readErr := read(d, cursor)
		if readErr != nil {
			return nil, "", fmt.Errorf("%s: %w", what, forgetIfUnauthorized(ctx, store, readErr))
		}

		got, next := res.page()

		return got, next, nil
	}, T.listID)
	if err != nil {
		return nil, err
	}

	out := make([]U, 0, len(items))
	for _, item := range items {
		out = append(out, convert(item))
	}

	return out, nil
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
