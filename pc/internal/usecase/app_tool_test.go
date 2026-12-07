package usecase

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestAppToolUsecase_Call(t *testing.T) {
	t.Parallel()

	const (
		key    = "one-time-key"
		folder = "/work/videos/v1"
	)

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	id := request.NewID()
	stepErr := &StepError{Output: "✗ index.html がありません"}

	str := func(s string) *string { return &s }
	page := func(n int64) *int64 { return &n }

	tests := []appToolCase{
		{
			name: "guide は節の文を返し、ログに残す", text: "## 作り方",
			input:     CallAppToolInput{Tool: "guide", Section: str("workflow")},
			want:      &AppToolOutput{Content: []AppToolContent{{Text: "## 作り方"}}},
			wantCalls: []string{"guide workflow"},
			wantLogs:  []string{"info app_tool guide: ok"},
		},
		{
			name: "deck_init は出力先の中のデッキに題を渡す", text: "作成しました",
			input:     CallAppToolInput{Tool: "deck_init", Deck: str(""), Title: str("sync の使い方")},
			want:      &AppToolOutput{Content: []AppToolContent{{Text: "作成しました"}}},
			wantCalls: []string{"init " + folder + " sync の使い方"},
			wantLogs:  []string{"info app_tool deck_init: ok: 作成しました"},
		},
		{
			name: "deck_check はデッキを検査した出力を返す", text: "エラー 0 件",
			input:     CallAppToolInput{Tool: "deck_check", Deck: str("deck")},
			want:      &AppToolOutput{Content: []AppToolContent{{Text: "エラー 0 件"}}},
			wantCalls: []string{"check " + folder + "/deck"},
			wantLogs:  []string{"info app_tool deck_check: ok: エラー 0 件"},
		},
		{
			name: "deck_still は並びの文と画像を返し、続きの page を書く",
			stills: &DeckStills{
				Total: 30, Labels: []string{"intro 文0", "intro 文1"}, Images: [][]byte{{0xff, 0xd8}},
			},
			input: CallAppToolInput{Tool: "deck_still", Deck: str(""), Scenes: str("intro"), Page: page(1)},
			want: &AppToolOutput{Content: []AppToolContent{
				{Text: "静止画 1〜2 枚目（全 30 枚）。1枚の画像に左上から右へ2列×3段で並べた。\n" +
					"1: intro 文0\n2: intro 文1\n続きは page 2 で取る。"},
				{Image: []byte{0xff, 0xd8}},
			}},
			wantCalls: []string{"still " + folder + " [intro] 1"},
			wantLogs: []string{
				"info app_tool deck_still: ok: 静止画 1〜2 枚目（全 30 枚）。1枚の画像に左上から右へ2列×3段で並べた。 " +
					"1: intro 文0 2: intro 文1 続きは page 2 で取る。",
			},
		},
		{
			name: "deck_still の page に静止画が無ければ、そう書く", stills: &DeckStills{Total: 3},
			input:     CallAppToolInput{Tool: "deck_still", Deck: str(""), Page: page(2)},
			want:      &AppToolOutput{Content: []AppToolContent{{Text: "静止画は 3 枚で、page 2 には無い。"}}},
			wantCalls: []string{"still " + folder + " [] 2"},
			wantLogs:  []string{"info app_tool deck_still: ok: 静止画は 3 枚で、page 2 には無い。"},
		},
		{
			name:      "命令の出力が長ければ、ほかのログと同じ 2000 文字で切って残す",
			text:      strings.Repeat("注", 2100),
			input:     CallAppToolInput{Tool: "deck_check", Deck: str("")},
			want:      &AppToolOutput{Content: []AppToolContent{{Text: strings.Repeat("注", 2100)}}},
			wantCalls: []string{"check " + folder},
			wantLogs: []string{
				"info app_tool deck_check: ok: " + strings.Repeat("注", 2000-len("app_tool deck_check: ok: ")),
			},
		},
		{
			name: "命令が失敗したら、出力の末尾を含む誤りをログに残す", deckErr: stepErr,
			input:     CallAppToolInput{Tool: "deck_init", Deck: str(""), Title: str("t")},
			wantCalls: []string{"init " + folder + " t"},
			wantLogs:  []string{"warn app_tool deck_init: STEP_FAILED: deck_init: " + stepErr.Error()},
			wantErr:   stepErr,
		},
		{
			name:    "鍵が合わなければ、ログに残さずに断る",
			input:   CallAppToolInput{Key: "other", Tool: "guide", Section: str("style")},
			wantErr: ErrAppToolUnauthorized,
		},
		{
			name: "作成中のセッションが無ければ断る", noSession: true,
			input:   CallAppToolInput{Key: "", Tool: "guide", Section: str("style")},
			wantErr: ErrAppToolUnauthorized,
		},
		{
			name:    "依頼の ID が今のセッションのものでなければ断る",
			input:   CallAppToolInput{RequestID: "other", Tool: "guide", Section: str("style")},
			wantErr: ErrAppToolUnauthorized,
		},
		{
			name: "依頼が作成中でなければ、道具を確かめる前に断る", state: request.StateCanceling,
			input:    CallAppToolInput{Tool: "deck_run"},
			wantLogs: []string{"warn app_tool deck_run: NOT_RUNNING: " + ErrAppToolNotRunning.Error()},
			wantErr:  ErrAppToolNotRunning,
		},
		{
			name: "依頼を読めなければ包んで返す", findErr: errFake,
			input:   CallAppToolInput{Tool: "guide", Section: str("style")},
			wantErr: errFake,
		},
		{
			name:     "知らない道具は断る",
			input:    CallAppToolInput{Tool: "deck_run"},
			wantLogs: []string{"warn app_tool deck_run: INVALID_ARGUMENT: " + agentconnection.ErrInvalidTool.Error()},
			wantErr:  agentconnection.ErrInvalidTool,
		},
		{
			name:    "引数の形が違えば、フォルダを確かめる前に断る",
			input:   CallAppToolInput{Tool: "deck_init", Deck: str("../x")},
			wantErr: agentconnection.ErrInvalidTitle,
		},
		{
			name: "出力先の外を指せば、命令を動かさずに断る", resolveErr: ErrOutsideFolder,
			input:   CallAppToolInput{Tool: "deck_check", Deck: str("link")},
			wantErr: ErrOutsideFolder,
		},
		{
			name: "命令が失敗したら包んで返す", deckErr: stepErr,
			input:     CallAppToolInput{Tool: "deck_check", Deck: str("")},
			wantCalls: []string{"check " + folder},
			wantErr:   stepErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc, decks, logs := tt.newUsecase(id, key, folder)
			uc.now = func() time.Time { return now }

			got, err := uc.Call(t.Context(), tt.inputFor(id, key))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Call() error = %v, want %v", err, tt.wantErr)
			}

			tt.checkCalls(t, decks.calls, logs.of(id))

			if tt.wantErr != nil {
				return
			}

			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("Call() = %v, want %v", got, tt.want)
			}
		})
	}
}

// appToolCase は、TestAppToolUsecase_Call の1つの場合。
type appToolCase struct {
	name       string
	noSession  bool
	state      request.State
	findErr    error
	resolveErr error
	deckErr    error
	text       string
	stills     *DeckStills
	input      CallAppToolInput
	want       *AppToolOutput
	wantCalls  []string
	wantLogs   []string
	wantErr    error
}

// newUsecase は、場合の記録と fake で AppToolUsecase を作る。
func (tt appToolCase) newUsecase(
	id request.ID,
	key, folder string,
) (*AppToolUsecase, *fakeMotionDeckClient, *fakeRequestLogRepository) {
	state := tt.state
	if state == "" {
		state = request.StateRunning
	}

	sess := AppToolSession{RequestID: id, Key: key, Folder: folder}
	if tt.noSession {
		sess = AppToolSession{}
	}

	requests := &fakeRequestQueueRepository{
		requests: []*request.Request{request.Reconstruct(request.Record{ID: id, State: state})},
		err:      tt.findErr,
	}
	logs := &fakeRequestLogRepository{}
	decks := &fakeMotionDeckClient{text: tt.text, stills: tt.stills, err: tt.deckErr}
	uc := NewAppToolUsecase(
		fakeAppToolSessionReader{session: sess},
		AppToolRecords{Requests: requests, Logs: logs},
		AppToolClients{Folders: &fakeFolderClient{resolveErr: tt.resolveErr}, Decks: decks},
	)

	return uc, decks, logs
}

// inputFor は、鍵と依頼の ID を省いた場合に、今のセッションのものを入れる。
func (tt appToolCase) inputFor(id request.ID, key string) CallAppToolInput {
	in := tt.input
	if in.Key == "" && !tt.noSession {
		in.Key = key
	}

	if in.RequestID == "" {
		in.RequestID = id.String()
	}

	return in
}

// checkCalls は、動かした命令と、残したログを確かめる。wantLogs が nil ならログは見ない。
func (tt appToolCase) checkCalls(t *testing.T, calls, logs []string) {
	t.Helper()

	if !slices.Equal(calls, tt.wantCalls) {
		t.Errorf("calls = %q, want %q", calls, tt.wantCalls)
	}

	if tt.wantLogs != nil && !slices.Equal(logs, tt.wantLogs) {
		t.Errorf("logs = %q, want %q", logs, tt.wantLogs)
	}
}

func TestAppToolErrorCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input error
		want  string
	}{
		{name: "鍵の誤り", input: ErrAppToolUnauthorized, want: "UNAUTHORIZED"},
		{name: "作成中でない", input: fmt.Errorf("call: %w", ErrAppToolNotRunning), want: "NOT_RUNNING"},
		{name: "引数の形", input: agentconnection.ErrInvalidPage, want: "INVALID_ARGUMENT"},
		{name: "出力先の外", input: fmt.Errorf("resolve: %w", ErrOutsideFolder), want: "OUTSIDE_FOLDER"},
		{
			name:  "local-tts の doctor の失敗",
			input: fmt.Errorf("x: %w: %w", ErrAppToolTTSNotReady, errFake),
			want:  "TTS_NOT_READY",
		},
		{name: "命令の失敗", input: &StepError{Output: "x"}, want: "STEP_FAILED"},
		{name: "表にない誤りも命令の失敗", input: errFake, want: "STEP_FAILED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := AppToolErrorCode(tt.input); got != tt.want {
				t.Errorf("AppToolErrorCode() = %q, want %q", got, tt.want)
			}
		})
	}
}
