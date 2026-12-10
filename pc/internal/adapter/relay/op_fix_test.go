package relay

import (
	"context"
	"reflect"
	"sync"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const testFixVideoID = "33333333-3333-4333-8333-333333333333"

// fakeVideoFixer は、手直しの中身を読む・保存する usecase の差し替え。受けた入力を残し、out か err を返す。
type fakeVideoFixer struct {
	mu      sync.Mutex
	reads   []usecase.ListFixContentVideoInput
	updates []usecase.UpdateVideoInput
	content usecase.VideoFixContentOutput
	saved   usecase.UpdateVideoOutput
	err     error
}

func (f *fakeVideoFixer) ListFixContent(
	_ context.Context,
	in usecase.ListFixContentVideoInput,
) (*usecase.VideoFixContentOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.reads = append(f.reads, in)
	if f.err != nil {
		return nil, f.err
	}

	return &f.content, nil
}

func (f *fakeVideoFixer) Update(_ context.Context, in usecase.UpdateVideoInput) (*usecase.UpdateVideoOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.updates = append(f.updates, in)
	if f.err != nil {
		return nil, f.err
	}

	return &f.saved, nil
}

// スマホの get_fix_content は、video_id を PC の画面と同じ usecase に渡し、場面ごとの文字とナレーションの文と内容の版を返す
// （設計書の「記録を読み取る」の op=fix_content）。
func TestClient_OpGetFixContent(t *testing.T) {
	t.Parallel()

	content := usecase.VideoFixContentOutput{
		ContentRevision: 2,
		Scenes: []usecase.VideoFixSceneOutput{{
			SceneID:    "intro",
			Texts:      []usecase.VideoFixElementOutput{{ElementID: "0:aa", Kind: "text", Value: "はじめに"}},
			Narrations: []usecase.VideoFixElementOutput{{ElementID: "1:bb", Kind: "narration", Value: "最初の文"}},
		}},
	}

	tests := []struct {
		name      string
		payload   string
		err       error
		want      string
		wantReads []usecase.ListFixContentVideoInput
	}{
		{
			name:    "場面の文字とナレーションの文と内容の版を返す",
			payload: `{"video_id":"` + testFixVideoID + `"}`,
			want: success(`{"content_revision":2,"scenes":[{"scene_id":"intro",` +
				`"texts":[{"element_id":"0:aa","kind":"text","value":"はじめに"}],` +
				`"narrations":[{"element_id":"1:bb","kind":"narration","value":"最初の文"}]}]}`),
			wantReads: []usecase.ListFixContentVideoInput{{VideoID: testFixVideoID}},
		},
		{
			name:      "無い動画は境界のコード",
			payload:   `{"video_id":"` + testFixVideoID + `"}`,
			err:       video.ErrNotFound,
			want:      rejected("VIDEO_NOT_FOUND", `null`),
			wantReads: []usecase.ListFixContentVideoInput{{VideoID: testFixVideoID}},
		},
		{
			name:    "video_id が無ければ INVALID_INPUT で、usecase を呼ばない",
			payload: `{}`,
			want:    rejected("INVALID_INPUT", `{"field":"video_id"}`),
		},
		{
			name:    "知らない項目は INVALID_INPUT",
			payload: `{"video_id":"` + testFixVideoID + `","cursor":null}`,
			want:    rejected("INVALID_INPUT", `{"field":"cursor"}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fixer := &fakeVideoFixer{content: content, err: tt.err}
			ops := Ops{Devices: fakeDeviceAuthorizer{}, Fixes: fixer}

			got := sendOp(t, ops, opMessageText("get_fix_content", tt.payload))
			checkJSON(t, got, tt.want)

			if !reflect.DeepEqual(fixer.reads, tt.wantReads) {
				t.Errorf("usecase への入力 = %+v, want %+v", fixer.reads, tt.wantReads)
			}
		})
	}
}

// スマホの save_fix は、直した文と内容の版を、スマホの ID を付けて PC の画面と同じ usecase に渡し、保存後の内容の版と
// 声の作り直しの依頼の ID を返す（設計書の「手直しを保存する（画面で直す）」）。
func TestClient_OpSaveFix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		payload         string
		clientRequestID string
		saved           usecase.UpdateVideoOutput
		err             error
		want            string
		wantUpdates     []usecase.UpdateVideoInput
	}{
		{
			name:            "文字だけなら保存後の内容の版と、依頼の ID の null を返す",
			payload:         saveFixPayload("2", testFixEdit, ""),
			clientRequestID: testClientRequestID,
			saved:           usecase.UpdateVideoOutput{ContentRevision: 3},
			want:            success(`{"content_revision":3,"request_id":null}`),
			wantUpdates:     savedFixInput(),
		},
		{
			name:            "ナレーションを直したら声の作り直しの依頼の ID を返す",
			payload:         saveFixPayload("2", testFixEdit, ""),
			clientRequestID: testClientRequestID,
			saved:           usecase.UpdateVideoOutput{ContentRevision: 3, RequestID: "rq"},
			want:            success(`{"content_revision":3,"request_id":"rq"}`),
			wantUpdates:     savedFixInput(),
		},
		{
			name:            "写しが残って断られたら、今の状態を detail に入れる",
			payload:         saveFixPayload("2", testFixEdit, ""),
			clientRequestID: testClientRequestID,
			err:             &usecase.StateConflictError{CurrentState: "failed"},
			want:            rejected("STATE_CONFLICT", `{"current_state":"failed"}`),
			wantUpdates:     savedFixInput(),
		},
		{
			name:    "client_request_id が無ければ INVALID_INPUT で、usecase を呼ばない",
			payload: saveFixPayload("2", testFixEdit, ""),
			want:    rejected("INVALID_INPUT", `{"field":"client_request_id"}`),
		},
		{
			name:            "内容の版が整数でなければ INVALID_INPUT",
			payload:         saveFixPayload(`"2"`, testFixEdit, ""),
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"expected_content_revision"}`),
		},
		{
			name: "直しに知らない項目があれば INVALID_INPUT（field=edits）",
			payload: saveFixPayload(
				"2", `{"scene_id":"intro","target":"text","element_id":"0:a","value":"序","kind":"text"}`, "",
			),
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"edits"}`),
		},
		{
			name:            "直しの項目が欠けていれば INVALID_INPUT（field=edits）",
			payload:         saveFixPayload("2", `{"scene_id":"intro","target":"text","value":"序"}`, ""),
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"edits"}`),
		},
		{
			name:            "知らない項目は INVALID_INPUT",
			payload:         saveFixPayload("2", testFixEdit, `,"agent":"codex"`),
			clientRequestID: testClientRequestID,
			want:            rejected("INVALID_INPUT", `{"field":"agent"}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fixer := &fakeVideoFixer{saved: tt.saved, err: tt.err}
			ops := Ops{Devices: fakeDeviceAuthorizer{}, Fixes: fixer}

			got := sendOp(t, ops, opMessageWithClientRequestID("save_fix", tt.payload, tt.clientRequestID))
			checkJSON(t, got, tt.want)

			if !reflect.DeepEqual(fixer.updates, tt.wantUpdates) {
				t.Errorf("usecase への入力 = %+v, want %+v", fixer.updates, tt.wantUpdates)
			}
		})
	}
}

// saveFixPayload は、save_fix の payload を作る。edits は配列の中身、extra は後ろに足す項目（無ければ空）。
func saveFixPayload(revision, edits, extra string) string {
	return `{"video_id":"` + testFixVideoID + `","expected_content_revision":` + revision + `,"edits":[` + edits + `]` +
		extra + `}`
}

// savedFixInput は、save_fix が usecase に渡す、testFixEdit を直す入力。
func savedFixInput() []usecase.UpdateVideoInput {
	return []usecase.UpdateVideoInput{{
		VideoID:                 testFixVideoID,
		ExpectedContentRevision: 2,
		DeviceID:                testOpDeviceID,
		Edits: []usecase.VideoEditInput{
			{SceneID: "intro", Target: "text", ElementID: "0:a", Value: "序"},
		},
	}}
}

const testFixEdit = `{"scene_id":"intro","target":"text","element_id":"0:a","value":"序"}`
