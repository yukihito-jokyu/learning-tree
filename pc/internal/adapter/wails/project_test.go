package wails

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// fakeProjectUsecase は、Delete だけを差し替える。ほかの操作は呼ばない（呼ぶと埋め込んだ nil の interface で止まる）。
type fakeProjectUsecase struct {
	projectUsecase

	out *usecase.DeleteProjectOutput
}

func (f fakeProjectUsecase) Delete(context.Context, usecase.DeleteProjectInput) (*usecase.DeleteProjectOutput, error) {
	return f.out, nil
}

// TestProjectService_Delete は、プロジェクトの削除の答えが、削除中にしたかを画面に deleting で渡すことを確かめる
// （本体の設計書の「プロジェクトを削除する」の出力。人が決めた（2026-12-10、PR #264 の質問で答えた））。
func TestProjectService_Delete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		out      *usecase.DeleteProjectOutput
		wantJSON string
	}{
		{
			name: "公開中で削除中にしたら deleting を true で渡す", out: &usecase.DeleteProjectOutput{Deleting: true},
			wantJSON: `{"deleting":true}`,
		},
		{
			name: "すぐ消したら deleting を false で渡す", out: &usecase.DeleteProjectOutput{},
			wantJSON: `{"deleting":false}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := NewProjectService(fakeProjectUsecase{out: tt.out})

			got, err := s.Delete(t.Context(), DeleteProjectRequest{ProjectID: "p1"})
			if err != nil {
				t.Fatalf("Delete() error = %v", err)
			}

			b, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}

			if string(b) != tt.wantJSON {
				t.Errorf("Delete() の JSON = %s, want %s", b, tt.wantJSON)
			}
		})
	}
}
