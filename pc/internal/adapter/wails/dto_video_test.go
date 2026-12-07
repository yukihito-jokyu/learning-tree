package wails

import (
	"encoding/json"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestNewVideoListResponse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		item usecase.VideoOutput
		want string
	}{
		{
			name: "元の動画は切り出し元を null にする",
			item: usecase.VideoOutput{ID: "r", Title: "第1回", State: "ready", DurationMs: 1000, Revision: 2},
			want: `{"id":"r","parentVideoId":null,"cutTimeMs":null,"term":null,"title":"第1回","state":"ready",` +
				`"durationMs":1000,"needsCutCheck":false,"watched":[],"failed":false,"revision":2}`,
		},
		{
			name: "派生は切り出し元を返す。切り出し点の 0 ミリ秒も null にしない",
			item: usecase.VideoOutput{
				ID: "c", ParentVideoID: "r", CutTimeMs: 0, Term: "EOF", Title: "EOF とは", State: "making",
				NeedsCutCheck: true, Failed: true,
			},
			want: `{"id":"c","parentVideoId":"r","cutTimeMs":0,"term":"EOF","title":"EOF とは","state":"making",` +
				`"durationMs":0,"needsCutCheck":true,"watched":[],"failed":true,"revision":0}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			res := newVideoListResponse(&usecase.VideoListOutput{Items: []usecase.VideoOutput{tt.item}})

			got, err := json.Marshal(res.Items[0])
			if err != nil {
				t.Fatal(err)
			}

			if string(got) != tt.want {
				t.Errorf("JSON = %s, want %s", got, tt.want)
			}
		})
	}
}
