//go:build !windows

package acp

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	sdk "github.com/coder/acp-go-sdk"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_Models(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		scenario string
		want     []string // 「値 表示名」の並び
		wantErr  bool
		// wantErrIs は、返すエラーが包む誤り。nil なら種類は見ない
		wantErrIs error
	}{
		{name: "category が model の項目の選択肢を、値と表示名の組で返す", scenario: "model", want: []string{"opus Opus", "haiku Haiku"}},
		{
			name:     "category が無ければ id が model の項目を使い、group に分かれた選択肢を順に並べる",
			scenario: "model_grouped",
			want:     []string{"opus Opus", "haiku Haiku"},
		},
		{name: "モデルの項目が無ければ errNoModelOption を返す", scenario: "model_none", wantErr: true, wantErrIs: errNoModelOption},
		{name: "configOptions が無ければ errNoModelOption を返す", scenario: "end", wantErr: true, wantErrIs: errNoModelOption},
		{name: "session/new がエラーを返せばエラーを返す", scenario: "auth", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			c, _ := startFakeClient(t, tt.scenario, dir)

			got, err := c.Models(t.Context(), agentconnection.AgentClaudeCode)
			if (err != nil) != tt.wantErr || (tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs)) {
				t.Fatalf("Models() error = %v, wantErr %v（%v）", err, tt.wantErr, tt.wantErrIs)
			}

			if tt.wantErr {
				return
			}

			pairs := []string{}
			for _, m := range got {
				pairs = append(pairs, m.Value()+" "+m.Name())
			}

			if !slices.Equal(pairs, tt.want) {
				t.Errorf("Models() = %q, want %q", pairs, tt.want)
			}

			checkProbeSession(t, dir)
		})
	}
}

func TestClient_Models_notConnected(t *testing.T) {
	t.Parallel()

	c := NewClient(Dirs{Agents: t.TempDir(), Data: t.TempDir()}, "/bin/sh", t.TempDir(), nil, ToolServer{})

	if _, err := c.Models(t.Context(), agentconnection.AgentCodex); !errors.Is(err, errNotConnected) {
		t.Fatalf("Models() error = %v, want errNotConnected", err)
	}
}

func TestRunSession_model(t *testing.T) {
	t.Parallel()

	tests := []modelSessionCase{
		{
			name:     "依頼のモデルを、モデルの項目の id で session/set_config_option に送り、今の値が変われば指示文を送る",
			scenario: "model", model: "haiku",
			wantConfig: `"configId":"model-picker","sessionId":"s1","value":"haiku"`,
		},
		{
			name:     "category が無ければ id が model の項目で変える",
			scenario: "model_grouped", model: "haiku",
			wantConfig: `"configId":"model","sessionId":"s1","value":"haiku"`,
		},
		{name: "モデルを指定しない依頼は session/set_config_option を送らない", scenario: "model"},
		{
			name:     "答えの今の値が依頼のモデルと違えば、指示文を送らずに model_unavailable にする",
			scenario: "model_mismatch", model: "haiku",
			wantConfig:  `"value":"haiku"`,
			wantFailure: agentconnection.FailureModelUnavailable,
		},
		{
			name:     "session/set_config_option がエラーを返せば、指示文を送らずに model_unavailable にする",
			scenario: "model_error", model: "haiku",
			wantConfig:  `"value":"haiku"`,
			wantFailure: agentconnection.FailureModelUnavailable,
		},
		{
			name:     "モデルの項目が無ければ、送らずに model_unavailable にする",
			scenario: "model_none", model: "haiku",
			wantFailure: agentconnection.FailureModelUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			lc, _ := startFakeAgent(t, tt.scenario, dir)

			got, err := runSession(t.Context(), lc, usecase.AgentPrompt{
				Agent: agentconnection.AgentClaudeCode, Cwd: dir, OutputFolder: outputFolder(dir), Text: "行列を3分で",
				Model: tt.model,
			}, func(usecase.AgentUpdate) {})

			tt.check(t, dir, got, err)
		})
	}
}

// modelSessionCase は、TestRunSession_model の1つの台本と、その答え。
type modelSessionCase struct {
	name     string
	scenario string
	model    string
	// wantConfig は、session/set_config_option に含まれる文。空なら送らない
	wantConfig  string
	wantFailure agentconnection.SessionFailure
}

// check は、送った session/set_config_option と、失敗なら指示文を送らずに理由を返したこと、
// 成功なら指示文を送って end_turn を返したことを確かめる。
func (tt modelSessionCase) check(t *testing.T, dir string, got *usecase.AgentResult, err error) {
	t.Helper()

	config, prompt := readRecord(t, dir, "config"), readRecord(t, dir, "prompt")
	if (tt.wantConfig == "") != (config == "") || !strings.Contains(config, tt.wantConfig) {
		t.Errorf("session/set_config_option = %q, want %q を含む", config, tt.wantConfig)
	}

	if tt.wantFailure == "" {
		if err != nil || got.StopReason != "end_turn" || prompt == "" {
			t.Errorf("runSession() = %+v, %v; 指示文 %q, want end_turn で送る", got, err, prompt)
		}

		return
	}

	se, ok := errors.AsType[*agentconnection.SessionError](err)
	if !ok || se.Failure != tt.wantFailure || prompt != "" {
		t.Errorf("runSession() error = %v; 指示文 %q, want 送らずに %s", err, prompt, tt.wantFailure)
	}
}

// checkProbeSession は、使い捨てのセッションの session/new に、作業の場所としてアプリのデータのフォルダ、
// 空の mcpServers、Claude Code の settingSources を空にした _meta を渡し、指示文を送らなかったことを確かめる。
func checkProbeSession(t *testing.T, dir string) {
	t.Helper()

	var got sdk.NewSessionRequest
	if err := json.Unmarshal([]byte(readRecord(t, dir, "session")), &got); err != nil {
		t.Fatal(err)
	}

	meta, err := json.Marshal(got.Meta)
	if err != nil {
		t.Fatal(err)
	}

	if got.Cwd != dataDir(dir) || got.McpServers == nil || len(got.McpServers) != 0 ||
		string(meta) != `{"claudeCode":{"options":{"settingSources":[]}}}` {
		t.Errorf("session/new = %+v, want cwd %s・空の mcpServers・settingSources が空", got, dataDir(dir))
	}

	if prompt := readRecord(t, dir, "prompt"); prompt != "" {
		t.Errorf("指示文を送った: %s", prompt)
	}
}
