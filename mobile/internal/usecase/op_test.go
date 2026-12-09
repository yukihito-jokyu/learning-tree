package usecase

import (
	"errors"
	"slices"
	"testing"
)

// testItem は、readAllPages の試験の1件。
type testItem struct{ id string }

func TestReadAllPages(t *testing.T) {
	t.Parallel()

	errBroken := errors.New("broken")

	tests := []struct {
		name      string
		page      func(cursor string) ([]testItem, string, error)
		want      []string
		wantCalls int
		wantErr   error
	}{
		{
			name: "続きの位置が無くなるまで読み、つなげる",
			page: pagesOf(map[string]page{
				"":    {ids: []string{"a", "b"}, next: "100"},
				"100": {ids: []string{"c"}},
			}),
			want:      []string{"a", "b", "c"},
			wantCalls: 2,
		},
		{
			name: "読む間に増えて同じ ID が2回来たら、後のものを捨てる",
			page: pagesOf(map[string]page{
				"":    {ids: []string{"a", "b"}, next: "100"},
				"100": {ids: []string{"b", "c"}},
			}),
			want:      []string{"a", "b", "c"},
			wantCalls: 2,
		},
		{
			name: "続きの位置が進まなければ取り次ぎ役が正しく答えないものとする",
			page: pagesOf(map[string]page{
				"":  {ids: []string{"a"}, next: "x"},
				"x": {ids: []string{"b"}, next: "x"},
			}),
			wantCalls: 2,
			wantErr:   ErrRelayUnavailable,
		},
		{
			name: "行き来する続きの位置は、読むページの上限で止める",
			page: pagesOf(map[string]page{
				"":    {ids: []string{"a"}, next: "100"},
				"100": {ids: []string{"b"}, next: "200"},
				"200": {ids: []string{"c"}, next: "100"},
			}),
			wantCalls: maxOpPages,
			wantErr:   ErrRelayUnavailable,
		},
		{
			name: "上限ちょうどのページ数なら読み終える",
			// 続きの位置は、読んだページの数だけ「x」を並べたもの
			page: func(cursor string) ([]testItem, string, error) {
				next := ""
				if len(cursor)+1 < maxOpPages {
					next = cursor + "x"
				}

				return []testItem{{id: cursor}}, next, nil
			},
			wantCalls: maxOpPages,
		},
		{
			name:      "ページの誤りはそのまま返す",
			page:      func(string) ([]testItem, string, error) { return nil, "", errBroken },
			wantCalls: 1,
			wantErr:   errBroken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			got, err := readAllPages(func(cursor string) ([]testItem, string, error) {
				calls++

				return tt.page(cursor)
			}, func(item testItem) string { return item.id })

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", calls, tt.wantCalls)
			}

			if tt.want != nil && !slices.Equal(idsOf(got), tt.want) {
				t.Errorf("ids = %v, want %v", idsOf(got), tt.want)
			}
		})
	}
}

// page は、1回分の答え。
type page struct {
	ids  []string
	next string
}

// pagesOf は、cursor ごとの答えを返す page の関数を作る。
func pagesOf(pages map[string]page) func(cursor string) ([]testItem, string, error) {
	return func(cursor string) ([]testItem, string, error) {
		p := pages[cursor]

		items := make([]testItem, 0, len(p.ids))
		for _, id := range p.ids {
			items = append(items, testItem{id: id})
		}

		return items, p.next, nil
	}
}

func idsOf(items []testItem) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.id)
	}

	return out
}
