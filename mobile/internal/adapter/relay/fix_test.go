package relay

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/mobile/internal/usecase"
)

// get_fix_content は video_id を送り、場面ごとの文字とナレーションの文と内容の版を読む（設計書の「記録を読み取る」の op=fix_content）。
func TestClient_GetFixContent(t *testing.T) {
	t.Parallel()

	server, received := newOpServer(t, http.StatusOK, `{"result":{"content_revision":2,"scenes":[{"scene_id":"intro",`+
		`"texts":[{"element_id":"0:aa","kind":"code","value":"x := 1"}],`+
		`"narrations":[{"element_id":"0:bb","kind":"narration","value":"最初の文"}]}]}}`)

	got, err := New(server.Client(), server.URL).
		GetFixContent(t.Context(), testDevice(), usecase.GetFixContentParams{VideoID: "v1"})
	if err != nil {
		t.Fatalf("GetFixContent: %v", err)
	}

	checkOpRequest(t, <-received, `{"op":"get_fix_content","payload":{"video_id":"v1"}}`)

	want := &usecase.GetFixContentResult{
		ContentRevision: 2,
		Scenes: []usecase.FixScene{{
			SceneID:    "intro",
			Texts:      []usecase.FixElement{{ElementID: "0:aa", Kind: "code", Value: "x := 1"}},
			Narrations: []usecase.FixElement{{ElementID: "0:bb", Kind: "narration", Value: "最初の文"}},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

// save_fix は直した文と内容の版と client_request_id を送り、保存後の内容の版と声の作り直しの依頼の ID を読む
// （設計書の「手直しを保存する（画面で直す）」）。PC が断ったときは、STATE_CONFLICT の今の状態も読む。
func TestClient_SaveFix(t *testing.T) {
	t.Parallel()

	params := usecase.SaveFixParams{
		ClientRequestID:         testClientRequestID,
		VideoID:                 "v1",
		ExpectedContentRevision: 2,
		Edits:                   []usecase.FixEdit{{SceneID: "intro", Target: "text", ElementID: "0:aa", Value: "序"}},
	}
	wantBody := `{"op":"save_fix","client_request_id":"` + testClientRequestID + `","payload":{"video_id":"v1",` +
		`"expected_content_revision":2,"edits":[{"scene_id":"intro","target":"text","element_id":"0:aa","value":"序"}]}}`

	tests := []struct {
		name      string
		status    int
		body      string
		want      *usecase.SaveFixResult
		wantCode  string
		wantState string
	}{
		{
			name:   "文字だけなら依頼の ID の null を空にする",
			status: http.StatusOK,
			body:   `{"result":{"content_revision":3,"request_id":null}}`,
			want:   &usecase.SaveFixResult{ContentRevision: 3},
		},
		{
			name:   "ナレーションを直したら声の作り直しの依頼の ID を読む",
			status: http.StatusOK,
			body:   `{"result":{"content_revision":3,"request_id":"rq"}}`,
			want:   &usecase.SaveFixResult{ContentRevision: 3, RequestID: "rq"},
		},
		{
			name:      "STATE_CONFLICT の今の状態を読む",
			status:    http.StatusConflict,
			body:      `{"code":"STATE_CONFLICT","detail":{"current_state":"canceled"}}`,
			wantCode:  "STATE_CONFLICT",
			wantState: "canceled",
		},
		{
			name:     "今の状態が null なら空にする",
			status:   http.StatusConflict,
			body:     `{"code":"STATE_CONFLICT","detail":{"current_state":null}}`,
			wantCode: "STATE_CONFLICT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server, received := newOpServer(t, tt.status, tt.body)

			got, err := New(server.Client(), server.URL).SaveFix(t.Context(), testDevice(), params)

			checkOpRequest(t, <-received, wantBody)
			checkOpError(t, err, nil, tt.wantCode, "")

			if tt.wantCode != "" {
				rejected, _ := errors.AsType[*usecase.RejectedError](err)
				if rejected.CurrentState != tt.wantState {
					t.Errorf("CurrentState = %q, want %q", rejected.CurrentState, tt.wantState)
				}

				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("result = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// 指示での手直しの create_request は、動画と直したいことを送り、テンプレートは送らない（設計書の「作成キューに入れる依頼を作る」の
// kind=instruct_fix の項目）。
func TestClient_CreateRequestInstructFix(t *testing.T) {
	t.Parallel()

	server, received := newOpServer(
		t,
		http.StatusOK,
		`{"result":{"request_id":"rq","video_id":"v1","duplicate":false}}`,
	)

	got, err := New(server.Client(), server.URL).CreateRequest(t.Context(), testDevice(), usecase.CreateRequestParams{
		ClientRequestID: testClientRequestID, Kind: "instruct_fix", ProjectID: "p1", VideoID: "v1",
		Instruction: "図を大きくしてください。",
	})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}

	checkOpRequest(t, <-received, `{"op":"create_request","client_request_id":"`+testClientRequestID+`","payload":`+
		`{"kind":"instruct_fix","project_id":"p1","video_id":"v1","instruction":"図を大きくしてください。"}}`)

	if want := (&usecase.CreateRequestResult{RequestID: "rq", VideoID: "v1"}); !reflect.DeepEqual(got, want) {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}
