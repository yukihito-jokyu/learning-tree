package acp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// mcpLatestVersion は、作成の AI が知らない版を求めたときに答える MCP の版。
	mcpLatestVersion = "2025-06-18"

	// JSON-RPC のエラーの番号。
	codeParseError     = -32700
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602

	// reasonNoAnswer は、中核が JSON で答えなかったときの理由。
	reasonNoAnswer = "中核が答えなかった"
)

// mcpVersions は、答えられる MCP の版。作成の AI が求めた版がこの中なら、その版で答える。
var mcpVersions = []string{mcpLatestVersion, "2025-03-26", "2024-11-05"}

// ToolServerConfig は、道具のサーバーとして起動したアプリが、環境変数で受けた中核の受け口の住所・一度だけの鍵のファイルのパス・依頼の ID。
type ToolServerConfig struct {
	URL       string
	KeyFile   string
	RequestID string
}

// mcpMessage は、MCP の JSON-RPC の1通。
type mcpMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ServeTools は、標準入出力で MCP の道具のサーバーとして話す（設計書の「作成のAIにアプリの道具を提供する」）。
// tools/list には道具の一覧を答え、tools/call は中核の受け口に HTTP で取り次ぐ。in が閉じたら戻る。
// 中核の答えが JSON でなければ、STEP_FAILED の結果に変える。
func ServeTools(ctx context.Context, in io.Reader, out io.Writer, cfg ToolServerConfig, hc *http.Client) error {
	s := &toolServer{cfg: cfg, hc: hc, out: out}
	r := bufio.NewReader(in)

	var calls sync.WaitGroup
	defer calls.Wait()

	for {
		line, err := r.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var m mcpMessage
			if jsonErr := json.Unmarshal(line, &m); jsonErr != nil {
				s.reply(
					mcpMessage{
						ID:    json.RawMessage(jsonNull),
						Error: &mcpError{Code: codeParseError, Message: jsonErr.Error()},
					},
				)
			} else if len(m.ID) > 0 && string(m.ID) != jsonNull {
				// 道具の呼出しは時間がかかるので、待つ間も ping などに答える
				calls.Go(func() { s.handle(ctx, m) })
			}
		}

		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("read mcp: %w", err)
		}
	}
}

// toolServer は、道具のサーバーの状態。out への書き込みは mu で1通ずつにする。
type toolServer struct {
	cfg ToolServerConfig
	hc  *http.Client

	mu  sync.Mutex
	out io.Writer
}

// handle は、id のある要求1つに答える。
func (s *toolServer) handle(ctx context.Context, m mcpMessage) {
	switch m.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		//nolint:errcheck // 版が読めなければ、新しい版で答える
		_ = json.Unmarshal(m.Params, &p)

		version := mcpLatestVersion
		if slices.Contains(mcpVersions, p.ProtocolVersion) {
			version = p.ProtocolVersion
		}

		s.reply(mcpMessage{ID: m.ID, Result: map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": toolServerName, "version": "1"},
		}})

	case "ping":
		s.reply(mcpMessage{ID: m.ID, Result: map[string]any{}})
	case "tools/list":
		s.reply(mcpMessage{ID: m.ID, Result: map[string]any{"tools": toolDefs}})
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			s.reply(mcpMessage{ID: m.ID, Error: &mcpError{Code: codeInvalidParams, Message: err.Error()}})

			return
		}

		s.reply(mcpMessage{ID: m.ID, Result: s.call(ctx, p.Name, p.Arguments)})

	default:
		s.reply(
			mcpMessage{ID: m.ID, Error: &mcpError{Code: codeMethodNotFound, Message: "unknown method: " + m.Method}},
		)
	}
}

// call は、道具の呼出しを、鍵を Authorization に、依頼の ID を本文に載せて中核の受け口に送る。
func (s *toolServer) call(ctx context.Context, name string, args json.RawMessage) toolCallResult {
	// json.Marshal は引数の文字列の中の <・>・& も \u003c などの6バイトに書き換え、SSML が中核の上限より早く大きくなる。
	// 作成の AI が送った文字のまま包む
	var body bytes.Buffer

	enc := json.NewEncoder(&body)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(toolCallRequest{RequestID: s.cfg.RequestID, Tool: name, Arguments: args}); err != nil {
		return errorResult(usecase.AppToolCodeInvalidArgument, err.Error())
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.URL+toolCallPath, &body)
	if err != nil {
		return errorResult(usecase.AppToolCodeStepFailed, err.Error())
	}

	// 鍵は呼ぶたびにファイルから読む。セッションが終わると中核がファイルを消すので、その後の呼出しは送らない
	key, err := os.ReadFile(s.cfg.KeyFile)
	if err != nil {
		return errorResult(usecase.AppToolCodeUnauthorized, "一度だけの鍵を読めなかった: "+err.Error())
	}

	req.Header.Set("Authorization", bearerPrefix+strings.TrimSpace(string(key)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.hc.Do(req)
	if err != nil {
		return errorResult(usecase.AppToolCodeStepFailed, reasonNoAnswer+": "+err.Error())
	}
	defer resp.Body.Close()

	var res toolCallResult
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil || resp.StatusCode != http.StatusOK {
		return errorResult(usecase.AppToolCodeStepFailed, fmt.Sprintf("%s（HTTP %d）", reasonNoAnswer, resp.StatusCode))
	}

	return res
}

func (s *toolServer) reply(m mcpMessage) {
	m.JSONRPC = "2.0"

	b, err := json.Marshal(m)
	if err != nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	//nolint:errcheck // 作成の AI との標準出力が閉じていれば、返す先が無い
	_, _ = s.out.Write(append(b, '\n'))
}
