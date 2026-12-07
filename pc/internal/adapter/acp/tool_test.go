package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// fakeAppTools は、受けた入力を残し、決まった答えを返す。
type fakeAppTools struct {
	got []usecase.CallAppToolInput
	out *usecase.AppToolOutput
	err error
}

func (f *fakeAppTools) Call(_ context.Context, in usecase.CallAppToolInput) (*usecase.AppToolOutput, error) {
	f.got = append(f.got, in)

	if f.err != nil {
		return nil, f.err
	}

	return f.out, nil
}

// TestServeTools は、道具のサーバーが MCP の要求に答え、tools/call を中核の受け口に取り次ぐことを、標準入出力で確かめる。
func TestServeTools(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// core は中核の受け口。nil なら ToolHandler に tools をつなぐ
		core     http.Handler
		tools    *fakeAppTools
		requests []string
		// want は、答えに順に含まれる文
		want      []string
		wantInput *usecase.CallAppToolInput
		// noKeyFile は、鍵のファイルを書かない（セッションが終わって消えた後）
		noKeyFile bool
	}{
		{
			name: "initialize は求めた版で答え、知らせには答えない",
			requests: []string{
				`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
				`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
				`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
			},
			want: []string{
				`"id":1,"result":{"capabilities":{"tools":{}},"protocolVersion":"2025-03-26",` +
					`"serverInfo":{"name":"learning-tree"`,
				`"id":2,"result":{}`,
			},
		},
		{
			name:     "tools/list は7つの道具を返し、引数の無い voice_list の required は空の配列にする",
			requests: []string{`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`},
			// 答えは1通なので、voice_list の引数の形と、その次の道具が voice_plan であることで確かめる
			want: []string{
				`声を使う前に呼ぶ。","inputSchema":{"properties":{},"required":[],"type":"object"}},{"name":"voice_plan"`,
			},
		},
		{
			name:     "tools/list の voice_plan は ssml を要る引数にする",
			requests: []string{`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`},
			want:     []string{`"required":["ssml"],"type":"object"}},{"name":"voice_speak"`},
		},
		{
			name:     "tools/list の最後の voice_speak は text と out を要る引数にする",
			requests: []string{`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`},
			want:     []string{`"required":["text","out"],"type":"object"}}]}}`},
		},
		{
			name: "voice_speak の text と out を中核に渡し、答えの JSON を文で返す",
			tools: &fakeAppTools{
				out: &usecase.AppToolOutput{Content: []usecase.AppToolContent{{Text: `{"out":"a.wav"}`}}},
			},
			requests: []string{
				`{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"voice_speak",` +
					`"arguments":{"text":"Q&A <入門>","out":"a.wav"}}}`,
			},
			want: []string{
				`"id":11,"result":{"content":[{"type":"text","text":"{\"out\":\"a.wav\"}"}],"isError":false}`,
			},
			wantInput: &usecase.CallAppToolInput{
				Key: "key-1", RequestID: "req-1", Tool: "voice_speak", Text: new("Q&A <入門>"), Out: new("a.wav"),
			},
		},
		{
			name: "voice_plan の ssml を中核に渡し、区切りの JSON を文で返す",
			tools: &fakeAppTools{
				out: &usecase.AppToolOutput{Content: []usecase.AppToolContent{{Text: `{"events":[]}`}}},
			},
			requests: []string{
				`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"voice_plan",` +
					`"arguments":{"ssml":"<speak>a</speak>","deck":"x"}}}`,
			},
			want: []string{`"id":8,"result":{"content":[{"type":"text","text":"{\"events\":[]}"}],"isError":false}`},
			wantInput: &usecase.CallAppToolInput{
				Key: "key-1", RequestID: "req-1", Tool: "voice_plan", Deck: new("x"), SSML: new("<speak>a</speak>"),
			},
		},
		{
			name: "tools/call は鍵と依頼の ID を付けて中核に送り、画像は base64 で返す",
			tools: &fakeAppTools{out: &usecase.AppToolOutput{Content: []usecase.AppToolContent{
				{Text: "静止画 1〜1 枚目"}, {Image: []byte{0xff, 0xd8}},
			}}},
			requests: []string{
				`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"deck_still",` +
					`"arguments":{"deck":"","page":2,"scenes":"intro","extra":true}}}`,
			},
			want: []string{
				`"id":7,"result":{"content":[{"type":"text","text":"静止画 1〜1 枚目"},` +
					`{"type":"image","data":"/9g=","mimeType":"image/jpeg"}],"isError":false}`,
			},
			wantInput: &usecase.CallAppToolInput{
				Key:       "key-1",
				RequestID: "req-1",
				Tool:      "deck_still",
				Deck:      new(""),
				Scenes:    new("intro"),
				Page:      new(int64(2)),
			},
		},
		{
			name: "引数の文字列の <・>・& は書き換えずに中核へ渡す",
			requests: []string{
				`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"deck_init",` +
					`"arguments":{"deck":"a<b>","title":"Q&A <入門>"}}}`,
			},
			want: []string{`"id":9,"result":{"content":[],"isError":false}`},
			wantInput: &usecase.CallAppToolInput{
				Key: "key-1", RequestID: "req-1", Tool: "deck_init", Deck: new("a<b>"), Title: new("Q&A <入門>"),
			},
		},
		{
			name: "引数の無い voice_list も、今までどおり中核へ渡す",
			requests: []string{
				`{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"voice_list","arguments":{}}}`,
			},
			want:      []string{`"id":10,"result":{"content":[],"isError":false}`},
			wantInput: &usecase.CallAppToolInput{Key: "key-1", RequestID: "req-1", Tool: "voice_list"},
		},
		{
			name:  "型の違う引数は無いものとして渡し、道具の誤りはコード付きの isError で返す",
			tools: &fakeAppTools{err: &usecase.StepError{Output: "✗ index.html がありません"}},
			requests: []string{
				`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"deck_still",` +
					`"arguments":{"deck":1,"page":"x","scenes":2}}}`,
			},
			want: []string{
				`"id":3,"result":{"content":[{"type":"text","text":"STEP_FAILED: ✗ index.html がありません"}],` +
					`"isError":true}`,
			},
			wantInput: &usecase.CallAppToolInput{
				Key: "key-1", RequestID: "req-1", Tool: "deck_still", Scenes: new(""), Page: new(int64(0)),
			},
		},
		{
			name: "中核の答えが JSON でなければ STEP_FAILED に変える",
			core: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "boom", http.StatusInternalServerError)
			}),
			requests: []string{`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"guide"}}`},
			want:     []string{`"text":"STEP_FAILED: 中核が答えなかった（HTTP 500）"}],"isError":true`},
		},
		{
			name:      "鍵のファイルが無ければ、中核に送らずに UNAUTHORIZED を返す",
			tools:     &fakeAppTools{err: errors.New("中核に届いてはいけない")},
			requests:  []string{`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"guide"}}`},
			want:      []string{`"id":6,"result":{"content":[{"type":"text","text":"UNAUTHORIZED: 一度だけの鍵を読めなかった`},
			noKeyFile: true,
		},
		{
			name:     "知らない要求は method not found",
			requests: []string{`{"jsonrpc":"2.0","id":5,"method":"resources/list"}`},
			want:     []string{`"id":5,"error":{"code":-32601`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tools := tt.tools
			if tools == nil {
				tools = &fakeAppTools{out: &usecase.AppToolOutput{}}
			}

			core := tt.core
			if core == nil {
				core = NewToolHandler(tools)
			}

			srv := httptest.NewServer(core)
			t.Cleanup(srv.Close)

			keyFile := toolKeyFile(t, !tt.noKeyFile)
			lines := serve(t, ToolServerConfig{URL: srv.URL, KeyFile: keyFile, RequestID: "req-1"}, tt.requests)

			checkLines(t, lines, tt.want)

			if tt.wantInput != nil && (len(tools.got) != 1 || !sameInput(tools.got[0], *tt.wantInput)) {
				t.Errorf("中核が受けた入力 = %+v, want %+v", tools.got, *tt.wantInput)
			}
		})
	}
}

func TestToolHandler_tooLarge(t *testing.T) {
	t.Parallel()

	tools := &fakeAppTools{}
	srv := httptest.NewServer(NewToolHandler(tools))
	t.Cleanup(srv.Close)

	body := `{"tool":"deck_init","arguments":{"title":"` + strings.Repeat("a", maxToolCall) + `"}}`

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+toolCallPath, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var res toolCallResult
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK || !res.IsError || res.Content[0].Text != "INVALID_ARGUMENT: "+reasonTooLarge ||
		len(tools.got) != 0 {
		t.Errorf("答え = %d %+v、usecase の呼出し %d 回", resp.StatusCode, res, len(tools.got))
	}
}

// checkLines は、答えの行の数が want と同じで、want の文をどれも含むことを確かめる。
func checkLines(t *testing.T, lines, want []string) {
	t.Helper()

	if len(lines) != len(want) {
		t.Fatalf("答え = %q, want %d 通", lines, len(want))
	}

	all := strings.Join(lines, "\n")
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("答え = %q, want %s を含む", lines, w)
		}
	}
}

// serve は、道具のサーバーに要求を1行ずつ送って入力を閉じ、答えの行を返す。
func serve(t *testing.T, cfg ToolServerConfig, requests []string) []string {
	t.Helper()

	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	done := make(chan error, 1)

	go func() {
		done <- ServeTools(t.Context(), inR, outW, cfg, http.DefaultClient)

		_ = outW.Close()
	}()

	go func() {
		for _, r := range requests {
			_, _ = io.WriteString(inW, r+"\n") //nolint:errcheck // 読み手が先に閉じても、答えの数で確かめる
		}

		_ = inW.Close()
	}()

	var lines []string

	sc := bufio.NewScanner(outR)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}

	if err := <-done; err != nil {
		t.Fatalf("ServeTools() error = %v", err)
	}

	return lines
}

func sameInput(a, b usecase.CallAppToolInput) bool {
	eq := func(x, y *string) bool { return (x == nil) == (y == nil) && (x == nil || *x == *y) }

	return a.Key == b.Key && a.RequestID == b.RequestID && a.Tool == b.Tool && eq(a.Section, b.Section) &&
		eq(a.Deck, b.Deck) && eq(a.Title, b.Title) && eq(a.Scenes, b.Scenes) && eq(a.SSML, b.SSML) &&
		eq(a.Text, b.Text) && eq(a.Out, b.Out) &&
		(a.Page == nil) == (b.Page == nil) && (a.Page == nil || *a.Page == *b.Page)
}

// toolKeyFile は、一時のフォルダの鍵のファイルのパスを返す。write なら鍵 key-1 を 0600 で書く。
func toolKeyFile(t *testing.T, write bool) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "key")
	if write {
		if err := os.WriteFile(path, []byte("key-1"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return path
}
