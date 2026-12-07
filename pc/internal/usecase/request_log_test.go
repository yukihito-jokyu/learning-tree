package usecase

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestRequestLogUsecase_List(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	id := request.NewID()

	tests := []struct {
		name    string
		input   string
		repoErr error
		want    []RequestLogOutput
		wantErr error
	}{
		{
			name:  "書いた順に返す",
			input: id.String(),
			want: []RequestLogOutput{
				{Seq: 1, At: now, Level: "info", Message: "台本を書きます"},
				{Seq: 2, At: now, Level: "error", Message: "接続が切れた"},
			},
		},
		{name: "ログが無ければ空", input: request.NewID().String(), want: []RequestLogOutput{}},
		{name: "ID の形が違えば ErrInvalidRequestID", input: "abc", wantErr: request.ErrInvalidRequestID},
		{name: "記録を読めなければエラーを包んで返す", input: id.String(), repoErr: errFake, wantErr: errFake},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			logs := &fakeRequestLogRepository{
				logs: map[request.ID][]string{id: {"info 台本を書きます", "error 接続が切れた"}},
				err:  tt.repoErr,
			}

			got, err := NewRequestLogUsecase(logs).List(t.Context(), ListRequestLogInput{RequestID: tt.input})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("List() error = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			// fake は書いた時刻を持たないので、時刻は比べない
			for i := range got.Items {
				got.Items[i].At = now
			}

			if !slices.Equal(got.Items, tt.want) {
				t.Errorf("List() = %+v, want %+v", got.Items, tt.want)
			}
		})
	}
}
