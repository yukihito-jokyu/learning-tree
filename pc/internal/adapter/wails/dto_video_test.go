package wails

import (
	"encoding/json"
	"testing"
	"time"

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
			name: "元の動画は切り出し元を null にし、内容の版を返す",
			item: usecase.VideoOutput{
				ID: "r", Title: "第1回", State: "ready", DurationMs: 1000, Revision: 2, ContentRevision: 3,
			},
			want: `{"id":"r","parentVideoId":null,"cutTimeMs":null,"term":null,"title":"第1回","state":"ready",` +
				`"durationMs":1000,"needsCutCheck":false,"watched":[],"failed":false,"revision":2,"collapsed":false,` +
				`"startImage":null,"cutImage":null,"contentRevision":3,"embedUrl":null}`,
		},
		{
			name: "持っている画面の画像の名前を返し、無い画像は null にする",
			item: usecase.VideoOutput{
				ID: "d", ParentVideoID: "r", CutTimeMs: 134000, Term: "io", Title: "io とは", State: "ready",
				StartImage: "start-1.jpg",
			},
			want: `{"id":"d","parentVideoId":"r","cutTimeMs":134000,"term":"io","title":"io とは","state":"ready",` +
				`"durationMs":0,"needsCutCheck":false,"watched":[],"failed":false,"revision":0,"collapsed":false,` +
				`"startImage":"start-1.jpg","cutImage":null,"contentRevision":0,"embedUrl":null}`,
		},
		{
			name: "派生は切り出し元と枝を閉じているかを返す。切り出し点の 0 ミリ秒も null にしない",
			item: usecase.VideoOutput{
				ID: "c", ParentVideoID: "r", CutTimeMs: 0, Term: "EOF", Title: "EOF とは", State: "making",
				NeedsCutCheck: true, Failed: true, Collapsed: true,
			},
			want: `{"id":"c","parentVideoId":"r","cutTimeMs":0,"term":"EOF","title":"EOF とは","state":"making",` +
				`"durationMs":0,"needsCutCheck":true,"watched":[],"failed":true,"revision":0,"collapsed":true,` +
				`"startImage":null,"cutImage":null,"contentRevision":0,"embedUrl":null}`,
		},
		{
			name: "YouTube に今の版が上がっていれば、埋め込みのページの住所を返す",
			item: usecase.VideoOutput{
				ID:              "y",
				Title:           "第2回",
				State:           "ready",
				DurationMs:      1000,
				ContentRevision: 2,
				YouTubeVideoID:  "abc_DEF-123",
			},
			want: `{"id":"y","parentVideoId":null,"cutTimeMs":null,"term":null,"title":"第2回","state":"ready",` +
				`"durationMs":1000,"needsCutCheck":false,"watched":[],"failed":false,"revision":0,"collapsed":false,` +
				`"startImage":null,"cutImage":null,"contentRevision":2,` +
				`"embedUrl":"http://127.0.0.1:4321/embed/abc_DEF-123"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			res := newVideoListResponse(
				&usecase.VideoListOutput{Items: []usecase.VideoOutput{tt.item}}, "http://127.0.0.1:4321",
			)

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

func TestNewDeletedVideoListResponse(t *testing.T) {
	t.Parallel()

	deadline := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	out := &usecase.DeletedVideoListOutput{Items: []usecase.DeletedVideoOutput{
		{DeleteGroupID: "g", Title: "io.Reader", DescendantCount: 2, RestoreDeadline: deadline},
	}}

	got, err := json.Marshal(newDeletedVideoListResponse(out))
	if err != nil {
		t.Fatal(err)
	}

	want := `{"items":[{"deleteGroupId":"g","title":"io.Reader","descendantCount":2,"restoreDeadline":1769817600000}]}`
	if string(got) != want {
		t.Errorf("newDeletedVideoListResponse() = %s, want %s", got, want)
	}

	empty, err := json.Marshal(newDeletedVideoListResponse(&usecase.DeletedVideoListOutput{}))
	if err != nil {
		t.Fatal(err)
	}

	if string(empty) != `{"items":[]}` {
		t.Errorf("空の一覧 = %s, want items を空の配列に", empty)
	}
}
