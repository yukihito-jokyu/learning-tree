package relay

import (
	"context"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const testClientRequestID = "22222222-2222-4222-8222-222222222222"

// fakeRequestCreator は、依頼を作る usecase の差し替え。受けた入力を残し、out か err を返す。
type fakeRequestCreator struct {
	mu  sync.Mutex
	got []usecase.CreateRequestInput
	out usecase.CreateRequestOutput
	err error
}

func (f *fakeRequestCreator) Create(
	_ context.Context,
	in usecase.CreateRequestInput,
) (*usecase.CreateRequestOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.got = append(f.got, in)
	if f.err != nil {
		return nil, f.err
	}

	return &f.out, nil
}

func (f *fakeRequestCreator) inputs() []usecase.CreateRequestInput {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.got
}

// fakeTemplateLister は、テンプレートの一覧の差し替え。
type fakeTemplateLister struct {
	items []usecase.TemplateListItemOutput
}

func (f fakeTemplateLister) List(context.Context) (*usecase.TemplateListOutput, error) {
	return &usecase.TemplateListOutput{Items: f.items}, nil
}

// スマホの create_request を、kind ごとの項目で依頼を作る usecase に渡し、スマホの ID と client_request_id を付ける
// （設計書の「スマホの操作を取り次ぐ」と「作成キューに入れる依頼を作る」）。
func TestClient_OpCreateRequest(t *testing.T) {
	t.Parallel()

	cut := int64(310000)
	agent := "codex"

	tests := []struct {
		name            string
		payload         string
		clientRequestID string
		out             usecase.CreateRequestOutput
		err             error
		want            string
		wantInput       *usecase.CreateRequestInput
	}{
		{
			name: "元の動画は題・解説する内容・テンプレートで頼み、作った依頼と動画の ID を返す",
			payload: `{"kind":"root","project_id":"pj","template_id":"tp","title":"固有値","description":"2行2列",` +
				`"agent":null}`,
			clientRequestID: testClientRequestID,
			out:             usecase.CreateRequestOutput{RequestID: "rq", VideoID: "vd"},
			want:            success(`{"request_id":"rq","video_id":"vd","duplicate":false}`),
			wantInput: &usecase.CreateRequestInput{
				Kind: "root", ProjectID: "pj", TemplateID: "tp", Title: "固有値", Description: "2行2列",
				DeviceID: testOpDeviceID, ClientRequestID: testClientRequestID,
			},
		},
		{
			name: "派生は切り出し元・時刻・用語で頼み、AI を選べる",
			payload: `{"kind":"derive","project_id":"pj","template_id":"tp","parent_video_id":"pv",` +
				`"cut_time_ms":310000,"term":"io.Copy","agent":"codex"}`,
			clientRequestID: testClientRequestID,
			out:             usecase.CreateRequestOutput{RequestID: "rq", VideoID: "vd"},
			want:            success(`{"request_id":"rq","video_id":"vd","duplicate":false}`),
			wantInput: &usecase.CreateRequestInput{
				Kind: "derive", ProjectID: "pj", TemplateID: "tp", ParentVideoID: "pv", CutTimeMs: &cut,
				Term: "io.Copy", Agent: &agent, DeviceID: testOpDeviceID, ClientRequestID: testClientRequestID,
			},
		},
		{
			name:            "同じ client_request_id の送り直しは duplicate で前の依頼を返す",
			payload:         `{"kind":"root","project_id":"pj","template_id":"tp","title":"固有値","description":""}`,
			clientRequestID: testClientRequestID,
			out:             usecase.CreateRequestOutput{RequestID: "rq", VideoID: "vd", Duplicate: true},
			want:            success(`{"request_id":"rq","video_id":"vd","duplicate":true}`),
		},
		{
			name:            "作成の AI とつながっていなければ AGENT_OFFLINE",
			payload:         `{"kind":"root","project_id":"pj","template_id":"tp","title":"固有値","description":""}`,
			clientRequestID: testClientRequestID,
			err:             usecase.ErrAgentOffline,
			want:            rejected("AGENT_OFFLINE", `null`),
		},
		{
			name:    "client_request_id が無ければ INVALID_INPUT（field=client_request_id）",
			payload: `{"kind":"root","project_id":"pj","template_id":"tp","title":"固有値","description":""}`,
			want:    rejected("INVALID_INPUT", `{"field":"client_request_id"}`),
		},
		{
			name: "スマホはモデルを送らない。送れば INVALID_INPUT（field=model）",
			payload: `{"kind":"root","project_id":"pj","template_id":"tp","title":"t","description":"",` +
				`"model":"haiku"}`,
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"model"}`),
		},
		{
			name: "kind に関係しない項目は INVALID_INPUT（元の動画の term）",
			payload: `{"kind":"root","project_id":"pj","template_id":"tp","title":"t","description":"",` +
				`"term":"x"}`,
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"term"}`),
		},
		{
			name:            "kind が無ければ INVALID_INPUT（field=kind）",
			payload:         `{"project_id":"pj"}`,
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"kind"}`),
		},
		{
			name:            "知らない kind は INVALID_INPUT（field=kind）",
			payload:         `{"kind":"export","project_id":"pj"}`,
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"kind"}`),
		},
		{
			name: "時刻が整数でなければ INVALID_INPUT（field=cut_time_ms）",
			payload: `{"kind":"derive","project_id":"pj","template_id":"tp","parent_video_id":"pv",` +
				`"cut_time_ms":"05:10","term":"t"}`,
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"cut_time_ms"}`),
		},
		{
			name:            "題が無ければ INVALID_INPUT（field=title）",
			payload:         `{"kind":"root","project_id":"pj","template_id":"tp","description":""}`,
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"title"}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			creator := &fakeRequestCreator{out: tt.out, err: tt.err}
			ops := Ops{Devices: fakeDeviceAuthorizer{}, Requests: creator}

			got := sendOp(t, ops, opMessageWithClientRequestID("create_request", tt.payload, tt.clientRequestID))
			checkJSON(t, got, tt.want)

			if tt.wantInput == nil {
				return
			}

			inputs := creator.inputs()
			if len(inputs) != 1 || !reflect.DeepEqual(inputs[0], *tt.wantInput) {
				t.Errorf("usecase への入力 = %+v, want %+v", inputs, *tt.wantInput)
			}
		})
	}
}

// スマホの頼む画面のテンプレートの選択肢（設計書の「記録を読み取る」の op=templates。スマホには保存済みだけを返す）。
func TestClient_OpListTemplates(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	items := []usecase.TemplateListItemOutput{
		{
			ID: "r1", Kind: "root", Name: "回", Description: "1本", LengthLabel: "3分", Body: "{動画の題}",
			State: "saved", UpdatedAt: at, IsDefault: true,
		},
		{ID: "d1", Kind: "derive", Name: "用語", LengthLabel: "1分", State: "saved"},
		{ID: "d2", Kind: "derive", Name: "下書き", State: "draft"},
	}

	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{
			name:    "種類を送らなければ保存済みを全て返す",
			payload: `{}`,
			want: success(`{"items":[` +
				`{"id":"r1","kind":"root","name":"回","description":"1本","length_label":"3分","is_default":true},` +
				`{"id":"d1","kind":"derive","name":"用語","description":"","length_label":"1分","is_default":false}` +
				`],"next_cursor":null}`),
		},
		{
			name:    "template_kind で種類を絞る",
			payload: `{"template_kind":"derive"}`,
			want: success(`{"items":[` +
				`{"id":"d1","kind":"derive","name":"用語","description":"","length_label":"1分","is_default":false}` +
				`],"next_cursor":null}`),
		},
		{
			name:    "template_kind が root か derive でなければ INVALID_INPUT",
			payload: `{"template_kind":"export"}`,
			want:    rejected("INVALID_INPUT", `{"field":"template_kind"}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ops := Ops{Devices: fakeDeviceAuthorizer{}, Templates: fakeTemplateLister{items: items}}
			checkJSON(t, sendOp(t, ops, opMessageText("list_templates", tt.payload)), tt.want)
		})
	}
}

func opMessageWithClientRequestID(op, payload, clientRequestID string) string {
	id := `null`
	if clientRequestID != "" {
		id = `"` + clientRequestID + `"`
	}

	return `{"type":"op","id":"` + testOpID + `","device_id":"` + testOpDeviceID + `","op":"` + op +
		`","payload":` + payload + `,"client_request_id":` + id + `}`
}
