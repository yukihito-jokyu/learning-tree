package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	testOpID       = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	testOpDeviceID = "11111111-1111-4111-8111-111111111111"
)

// twoProjects は、testProjects(2) の list_projects の result。p000 は testVideos（失敗した作成中は作成中に数えない）、
// p001 は作成中の動画が1本。
// default_root_template_id・default_derive_template_id はプロジェクトの既定のテンプレートで、p001 だけが持つ。
const twoProjects = `{"items":[{"id":"p000","name":"名前0","description":"","video_count":4,"making":false,` +
	`"default_root_template_id":null,"default_derive_template_id":null},` +
	`{"id":"p001","name":"名前1","description":"","video_count":1,"making":true,` +
	`"default_root_template_id":"tr","default_derive_template_id":"td"}],"next_cursor":null}`

// pagedAnswer は、一覧の op_result のうち、TestClient_OpPaging が見る項目。
type pagedAnswer struct {
	Outcome string      `json:"outcome"`
	Result  pagedResult `json:"result"`
}

type pagedResult struct {
	Items      []pagedItem `json:"items"`
	NextCursor any         `json:"next_cursor"`
}

type pagedItem struct {
	ID string `json:"id"`
}

// fakeDeviceAuthorizer は、スマホの鍵（PC）の確かめの差し替え。err を返す。
type fakeDeviceAuthorizer struct{ err error }

func (f fakeDeviceAuthorizer) Authorize(context.Context, usecase.AuthorizeDeviceInput) error {
	return f.err
}

// fakeProjectLister は、プロジェクトの一覧の差し替え。
type fakeProjectLister struct{ items []usecase.ProjectOutput }

func (f fakeProjectLister) List(context.Context) (*usecase.ProjectListOutput, error) {
	return &usecase.ProjectListOutput{Items: f.items}, nil
}

// fakeVideoLister は、動画の一覧の差し替え。プロジェクトごとの動画を返す。project_id が none なら project.ErrNotFound、
// conflict なら今の状態 running の StateConflictError、ほかの知らないプロジェクトは動画が無い。
type fakeVideoLister struct {
	byProject map[string][]usecase.VideoOutput
}

func (f fakeVideoLister) List(_ context.Context, in usecase.ListVideoInput) (*usecase.VideoListOutput, error) {
	switch in.ProjectID {
	case "none":
		return nil, fmt.Errorf("find project: %w", project.ErrNotFound)
	case "conflict":
		return nil, &usecase.StateConflictError{CurrentState: "running"}
	default:
		return &usecase.VideoListOutput{Items: f.byProject[in.ProjectID]}, nil
	}
}

// 作った順に、元の動画 r1、r1 の派生 c1、元の動画 r2、c1 の派生 g1 を並べる。
var testVideos = []usecase.VideoOutput{
	{ID: "r1", Title: "第1回", State: "ready", DurationMs: 420000, YouTubeVideoID: "dQw4w9WgXcQ"},
	{
		ID:            "c1",
		ParentVideoID: "r1",
		CutTimeMs:     134000,
		Term:          "io.Reader",
		Title:         "io.Readerとは",
		State:         "ready",
		DurationMs:    220000,
		// 公開中に手直しして、前の内容の版だけが YouTube に上がっている
		YouTubeOutdated: true,
	},
	{ID: "r2", Title: "第2回", State: "making", Failed: true},
	{
		ID:            "g1",
		ParentVideoID: "c1",
		CutTimeMs:     130000,
		Term:          "バッファ",
		Title:         "bufio",
		State:         "ready",
		DurationMs:    150000,
	},
}

// スマホの操作（設計書「スマホの操作を取り次ぐ」）に、op_result で答えることを確かめる。
func TestClient_Op(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		authorizeErr error
		op           string
		payload      string
		want         string
	}{
		{
			name:    "list_projects はプロジェクトの id・name・description を返す",
			op:      "list_projects",
			payload: `{}`,
			want:    success(twoProjects),
		},
		{
			name:    "list_videos は親の下に派生を並べ、深さと切り出し元と、前の版だけが YouTube に上がっているかを返す",
			op:      "list_videos",
			payload: `{"project_id":"pj"}`,
			want: `{"type":"op_result","id":"` + testOpID + `","outcome":"success","result":{"items":[` +
				`{"id":"r1","title":"第1回","state":"ready","parent_video_id":null,"cut_time_ms":null,"term":null,` +
				`"duration_ms":420000,"depth":0,"failed":false,"youtube_video_id":"dQw4w9WgXcQ",` +
				`"youtube_outdated":false},` +
				`{"id":"c1","title":"io.Readerとは","state":"ready","parent_video_id":"r1","cut_time_ms":134000,` +
				`"term":"io.Reader",` +
				`"duration_ms":220000,"depth":1,"failed":false,"youtube_video_id":null,"youtube_outdated":true},` +
				`{"id":"g1","title":"bufio","state":"ready","parent_video_id":"c1","cut_time_ms":130000,` +
				`"term":"バッファ",` +
				`"duration_ms":150000,"depth":2,"failed":false,"youtube_video_id":null,"youtube_outdated":false},` +
				`{"id":"r2","title":"第2回","state":"making","parent_video_id":null,"cut_time_ms":null,"term":null,` +
				`"duration_ms":0,"depth":0,"failed":true,"youtube_video_id":null,"youtube_outdated":false}` +
				`],"next_cursor":null}}`,
		},
		{
			name:         "PC で外したスマホには unauthorized を返す",
			authorizeErr: device.ErrRevoked,
			op:           "list_projects",
			payload:      `{}`,
			want:         `{"type":"op_result","id":"` + testOpID + `","outcome":"unauthorized"}`,
		},
		{
			name:         "スマホの鍵（PC）は op の形より先に見る",
			authorizeErr: device.ErrRevoked,
			op:           "drop_all",
			payload:      `{"x":1}`,
			want:         `{"type":"op_result","id":"` + testOpID + `","outcome":"unauthorized"}`,
		},
		{
			name:         "PC に記録が無いスマホは鍵を消させず、DEVICE_NOT_FOUND で断る",
			authorizeErr: device.ErrNotFound,
			op:           "list_projects",
			payload:      `{}`,
			want: `{"type":"op_result","id":"` + testOpID + `","outcome":"rejected",` +
				`"code":"DEVICE_NOT_FOUND","detail":null}`,
		},
		{
			name:    "未知のキーは、そのキーを field にして INVALID_INPUT",
			op:      "list_projects",
			payload: `{"extra":1}`,
			want:    rejected("INVALID_INPUT", `{"field":"extra"}`),
		},
		{
			name:    "list_videos に project_id が無ければ INVALID_INPUT",
			op:      "list_videos",
			payload: `{}`,
			want:    rejected("INVALID_INPUT", `{"field":"project_id"}`),
		},
		{
			name:    "project_id が文字列でなければ INVALID_INPUT",
			op:      "list_videos",
			payload: `{"project_id":1}`,
			want:    rejected("INVALID_INPUT", `{"field":"project_id"}`),
		},
		{
			name:    "cursor が十進の数でなければ INVALID_INPUT",
			op:      "list_projects",
			payload: `{"cursor":"abc"}`,
			want:    rejected("INVALID_INPUT", `{"field":"cursor"}`),
		},
		{
			name:    "cursor の null は始めから",
			op:      "list_projects",
			payload: `{"cursor":null}`,
			want:    success(twoProjects),
		},
		{
			name:    "無いプロジェクトは境界のコードで断る",
			op:      "list_videos",
			payload: `{"project_id":"none"}`,
			want:    rejected("PROJECT_NOT_FOUND", `null`),
		},
		{
			name:    "境界のエラーの補足（今の状態）を detail に入れる",
			op:      "list_videos",
			payload: `{"project_id":"conflict"}`,
			want:    rejected("STATE_CONFLICT", `{"current_state":"running"}`),
		},
		{
			name:    "まだ作っていない op は INVALID_INPUT（field=op）",
			op:      "get_image",
			payload: `{}`,
			want:    rejected("INVALID_INPUT", `{"field":"op"}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			projects := testProjects(2)
			projects[1].DefaultRootTemplateID, projects[1].DefaultDeriveTemplateID = "tr", "td"

			ops := Ops{
				Devices:  fakeDeviceAuthorizer{err: tt.authorizeErr},
				Projects: fakeProjectLister{items: projects},
				Videos: fakeVideoLister{byProject: map[string][]usecase.VideoOutput{
					"pj":   testVideos,
					"p000": testVideos,
					"p001": {{ID: "m1", Title: "作成中", State: "making"}},
				}},
			}

			got := sendOp(t, ops, opMessageText(tt.op, tt.payload))
			checkJSON(t, got, tt.want)
		})
	}
}

// 一覧は100件ずつに分け、続きの位置を next_cursor で返す（設計書「記録を読み取る」の最大サイズ）。
func TestClient_OpPaging(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		count      int
		cursor     string
		wantFirst  string
		wantLen    int
		wantCursor any
	}{
		{name: "101件の始めは100件と続きの位置", count: 101, cursor: `null`, wantFirst: "p000", wantLen: 100, wantCursor: "100"},
		{name: "続きの位置からは残りの1件", count: 101, cursor: `"100"`, wantFirst: "p100", wantLen: 1, wantCursor: nil},
		{name: "ちょうど100件なら続きは無い", count: 100, cursor: `null`, wantFirst: "p000", wantLen: 100, wantCursor: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ops := Ops{
				Devices:  fakeDeviceAuthorizer{},
				Projects: fakeProjectLister{items: testProjects(tt.count)},
				Videos:   fakeVideoLister{},
			}
			got := sendOp(t, ops, opMessageText("list_projects", `{"cursor":`+tt.cursor+`}`))

			var answer pagedAnswer
			if err := json.Unmarshal([]byte(got), &answer); err != nil {
				t.Fatalf("答えが JSON でない: %v", err)
			}

			if answer.Outcome != "success" || len(answer.Result.Items) != tt.wantLen ||
				answer.Result.Items[0].ID != tt.wantFirst || answer.Result.NextCursor != tt.wantCursor {
				t.Errorf("答え = %s", got)
			}
		})
	}
}

func rejected(code, detail string) string {
	return `{"type":"op_result","id":"` + testOpID + `","outcome":"rejected","code":"` + code +
		`","detail":` + detail + `}`
}

// success は、result を持つ success の op_result の文。
func success(result string) string {
	return `{"type":"op_result","id":"` + testOpID + `","outcome":"success","result":` + result + `}`
}

func testProjects(n int) []usecase.ProjectOutput {
	out := make([]usecase.ProjectOutput, 0, n)
	for i := range n {
		out = append(out, usecase.ProjectOutput{ID: fmt.Sprintf("p%03d", i), Name: fmt.Sprintf("名前%d", i)})
	}

	return out
}

func opMessageText(op, payload string) string {
	return `{"type":"op","id":"` + testOpID + `","device_id":"` + testOpDeviceID + `","op":"` + op +
		`","payload":` + payload + `,"client_request_id":null}`
}

// sendOp は、ops で答える Client をつなぎ、差し替えの取り次ぎ役から op の1通を送り、返ってきた op_result を返す。
func sendOp(t *testing.T, ops Ops, op string) string {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), testDeadline)
	defer cancel()

	received := make(chan string, 16)
	answers := make(chan string, 4)
	cred := fakeRelay(t, func(ctx context.Context, conn *websocket.Conn) {
		send(ctx, conn, `{"type":"hello_ok","devices":[]}`)
		send(ctx, conn, op)

		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}

			if string(raw) == pingText {
				send(ctx, conn, `{"type":"pong"}`)

				continue
			}

			answers <- string(raw)
		}
	}, received)

	c := NewClient(nil, &recordDevices{calls: make(chan string, 16)}, ops)
	c.handshakeTimeout = testDeadline
	c.pingInterval = testWait
	c.pongTimeout = testDeadline

	if _, err := c.Connect(ctx, cred); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	select {
	case got := <-answers:
		return got
	case <-time.After(testDeadline):
		t.Fatal("op_result が来ない")

		return ""
	}
}

// checkJSON は、got と want が同じ JSON の値であることを確かめる。
func checkJSON(t *testing.T, got, want string) {
	t.Helper()

	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("答えが JSON でない: %v: %s", err, got)
	}

	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("期待値が JSON でない: %v", err)
	}

	if !reflect.DeepEqual(g, w) {
		t.Errorf("答え\n got: %s\nwant: %s", got, strings.TrimSpace(want))
	}
}
