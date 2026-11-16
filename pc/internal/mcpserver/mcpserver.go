// Package mcpserver は、作成の AI が子のプロセスとして起動するアプリの道具の MCP サーバー（stdio、IF040）。
// 道具の実行は中核へ HTTP で渡し、自分では何も実行しない。
package mcpserver

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Config は中核の受け口の住所と、依頼ごとの一度だけの鍵。環境変数 LT_CORE・LT_KEY で受ける。
type Config struct {
	CoreURL string
	Key     string
	Tools   []map[string]any
}

// Serve は in から JSON-RPC を 1 行ずつ読み、out に答える。in が閉じたら戻る。
func Serve(in io.Reader, out io.Writer, cfg Config) error {
	var mu sync.Mutex
	var wg sync.WaitGroup
	send := func(m any) {
		b, _ := json.Marshal(m)
		mu.Lock()
		_, _ = out.Write(append(b, '\n')) // 書けなければ AI 側が切れたので続けられない
		mu.Unlock()
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if json.Unmarshal(sc.Bytes(), &m) != nil || m.Method == "" {
			continue
		}
		hasID := len(m.ID) > 0 && string(m.ID) != "null"
		switch m.Method {
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(m.Params, &p) // 無ければ空の版を返す
			send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": map[string]any{"protocolVersion": p.ProtocolVersion,
				"capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "learning-tree", "version": "0.1.0"}}})
		case "tools/list":
			send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": map[string]any{"tools": cfg.Tools}})
		case "ping":
			send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": map[string]any{}})
		case "tools/call":
			id, params := m.ID, m.Params
			wg.Add(1)
			go func() {
				defer wg.Done()
				req, _ := http.NewRequest("POST", cfg.CoreURL+"/tool/", bytes.NewReader(params))
				req.Header.Set("Authorization", "Bearer "+cfg.Key)
				res, err := client.Do(req)
				var result json.RawMessage
				if err != nil {
					result = toolError("NOT_RUNNING: アプリの中核につながらない")
				} else {
					result, _ = io.ReadAll(res.Body)
					_ = res.Body.Close()
					// 中核の答えが JSON でなければ、答えを返さずに止まらないよう isError の結果に変える。
					if !json.Valid(result) {
						result = toolError(fmt.Sprintf("STEP_FAILED: アプリの中核の答えが読めない（状態 %d）", res.StatusCode))
					}
				}
				send(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
			}()
		default:
			if hasID {
				send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": map[string]any{"code": -32601, "message": "method not found"}})
			}
		}
	}
	wg.Wait()
	return sc.Err()
}

func toolError(text string) json.RawMessage {
	b, _ := json.Marshal(map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": true})
	return b
}
