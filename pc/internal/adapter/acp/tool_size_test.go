package acp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/requestlog"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// TestServeTools_voicePlanSize は、道具のサーバーから中核の受け口・AppToolUsecase・domain の検査までを通して、
// ssml がタグの多いものも日本語も64KiBちょうどまで通り、1バイト超は ssml の誤り（INVALID_ARGUMENT）になることを確かめる。
func TestServeTools_voicePlanSize(t *testing.T) {
	t.Parallel()

	tags := `<break time="500ms"/><mark name="m"/>` + "\n"
	japanese := "<s>はじめに、\"引用\"を読みます。</s>\n"
	// 包み直しで <・>・& を6バイトに書き換えると、64KiB が3倍を超える
	markup := "<p><s>&amp;</s></p>\n"

	tests := []struct {
		name     string
		ssml     string
		want     string // 答えに含む文
		wantPlan bool   // local-tts の plan まで届く
	}{
		{
			name: "タグの多い64KiBちょうどの ssml は通る", ssml: sizedSSML(tags, agentconnection.MaxSSMLBytes),
			want: `"text":"{}"}],"isError":false`, wantPlan: true,
		},
		{
			name: "日本語と引用符の多い64KiBちょうどの ssml は通る", ssml: sizedSSML(japanese, agentconnection.MaxSSMLBytes),
			want: `"text":"{}"}],"isError":false`, wantPlan: true,
		},
		{
			name: "<・>・& の多い64KiBちょうどの ssml も、包み直しで大きくせずに通す",
			ssml: sizedSSML(markup, agentconnection.MaxSSMLBytes),
			want: `"text":"{}"}],"isError":false`, wantPlan: true,
		},
		{
			name: "64KiBを1バイト超える ssml は、呼出しの大きさではなく ssml の誤りで断る",
			ssml: sizedSSML(tags, agentconnection.MaxSSMLBytes+1),
			want: `"text":"INVALID_ARGUMENT: agentconnection: invalid ssml"}],"isError":true`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if len(tt.ssml) != agentconnection.MaxSSMLBytes && len(tt.ssml) != agentconnection.MaxSSMLBytes+1 {
				t.Fatalf("ssml = %d bytes", len(tt.ssml))
			}

			tts := &sizeTTS{}
			srv := httptest.NewServer(NewToolHandler(newSizeUsecase(tts)))
			t.Cleanup(srv.Close)

			lines := serve(
				t,
				ToolServerConfig{URL: srv.URL, KeyFile: toolKeyFile(t, true), RequestID: sizeRequestID.String()},
				[]string{voicePlanLine(t, tt.ssml)},
			)

			checkLines(t, lines, []string{tt.want})

			if got := len(tts.planned); (got == 1) != tt.wantPlan || (tt.wantPlan && tts.planned[0] != tt.ssml) {
				t.Errorf("plan に届いた ssml = %d 件, want plan まで届く %v で同じ中身", got, tt.wantPlan)
			}
		})
	}
}

var sizeRequestID = request.NewID()

// sizedSSML は、unit を並べた <speak> の文書を、足りない分を a で埋めてちょうど size バイトにする。
func sizedSSML(unit string, size int) string {
	const head, tail = "<speak>", "</speak>"

	var b strings.Builder

	b.WriteString(head)

	for b.Len()+len(unit)+len(tail) <= size {
		b.WriteString(unit)
	}

	b.WriteString(strings.Repeat("a", size-b.Len()-len(tail)))
	b.WriteString(tail)

	return b.String()
}

// voicePlanLine は、作成の AI（Node の JSON.stringify と同じく <・>・& を書き換えない）が送る voice_plan の1行を返す。
func voicePlanLine(t *testing.T, ssml string) string {
	t.Helper()

	var b bytes.Buffer

	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)

	msg := map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "voice_plan", "arguments": map[string]any{"ssml": ssml}},
	}
	if err := enc.Encode(msg); err != nil {
		t.Fatal(err)
	}

	return strings.TrimSuffix(b.String(), "\n")
}

// newSizeUsecase は、作成中の依頼1つと鍵 key-1 のセッションで、本物の AppToolUsecase を作る。
func newSizeUsecase(tts usecase.LocalTTSClient) *usecase.AppToolUsecase {
	return usecase.NewAppToolUsecase(
		sizeSession{},
		usecase.AppToolRecords{Requests: sizeRequests{}, Logs: sizeLogs{}},
		usecase.AppToolClients{TTS: tts},
	)
}

type sizeSession struct{}

func (sizeSession) AppToolSession() usecase.AppToolSession {
	return usecase.AppToolSession{RequestID: sizeRequestID, Key: "key-1", Folder: "/work"}
}

// sizeRequests は、どの ID にも作成中の依頼を返す。
type sizeRequests struct{}

func (sizeRequests) FindByID(_ context.Context, id request.ID) (*request.Request, error) {
	return request.Reconstruct(request.Record{ID: id, State: request.StateRunning}), nil
}

func (sizeRequests) ListByState(context.Context, request.State) ([]*request.Request, error) {
	return nil, nil
}

func (sizeRequests) CountActive(context.Context) (int64, error) { return 0, nil }

func (sizeRequests) UpdateState(context.Context, *request.Request) error { return nil }

type sizeLogs struct{}

func (sizeLogs) Append(context.Context, *requestlog.RequestLog) error { return nil }

func (sizeLogs) ListByRequest(context.Context, request.ID) ([]*requestlog.RequestLog, error) {
	return nil, nil
}

// sizeTTS は、plan に届いた ssml を残し、空の区切りを返す local-tts。
type sizeTTS struct {
	planned []string
}

func (*sizeTTS) Status(context.Context) (*usecase.LocalTTSStatus, error) {
	return &usecase.LocalTTSStatus{}, nil
}

func (*sizeTTS) Speak(context.Context, usecase.TTSSpeech) ([]byte, error) { return nil, nil }

func (*sizeTTS) SpeakFile(context.Context, usecase.TTSSpeech, string) (float64, error) { return 0, nil }

func (*sizeTTS) SpeakSSML(context.Context, usecase.TTSSpeech, string, func(usecase.TTSSpeechResult) error) error {
	return nil
}

func (*sizeTTS) AddVoice(context.Context, usecase.TTSVoiceAddition) ([]byte, error) { return nil, nil }

func (s *sizeTTS) Plan(_ context.Context, ssml string) (string, error) {
	s.planned = append(s.planned, ssml)

	return "{}", nil
}
