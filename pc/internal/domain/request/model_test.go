package request_test

import (
	"errors"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestResolveModel(t *testing.T) {
	t.Parallel()

	listed := []string{"opus", "haiku"}

	tests := []struct {
		name         string
		listed       []string
		defaultModel string
		input        *string
		want         string
		wantErr      error
	}{
		{name: "送らなければ指定しない（空）", listed: listed, defaultModel: "haiku", want: ""},
		{name: "一覧にある値はそのまま", listed: listed, input: new("opus"), want: "opus"},
		{name: "一覧に無い値は ErrInvalidModel", listed: listed, input: new("sonnet"), wantErr: request.ErrInvalidModel},
		{
			name:    "一覧にあっても空の文字列は ErrInvalidModel（依頼に入れない）",
			listed:  []string{"opus", ""},
			input:   new(""),
			wantErr: request.ErrInvalidModel,
		},
		{name: "一覧が空なら、設定の既定の値は受ける", defaultModel: "haiku", input: new("haiku"), want: "haiku"},
		{
			name:         "一覧が空なら、既定でない値は ErrInvalidModel",
			defaultModel: "haiku",
			input:        new("opus"),
			wantErr:      request.ErrInvalidModel,
		},
		{name: "一覧が空で既定も空なら、空の文字列は ErrInvalidModel", input: new(""), wantErr: request.ErrInvalidModel},
		{name: "一覧が空でも、送らなければ指定しない（空）", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := request.ResolveModel(tt.input, tt.listed, tt.defaultModel)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if got != tt.want {
				t.Errorf("got = %q, want %q", got, tt.want)
			}
		})
	}
}
