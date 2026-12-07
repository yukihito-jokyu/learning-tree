package acp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// bearerPrefix は、鍵を載せる Authorization の見出しの始まり。
	bearerPrefix = "Bearer "

	// 中核の受け口が断るときの理由。
	reasonTooLarge = "呼出しが132KiBを超えた（ssml は64KiBまで）"
	reasonNotJSON  = "呼出しが JSON でない"
)

// appToolCaller は、道具の呼出しに答える usecase。
type appToolCaller interface {
	Call(ctx context.Context, in usecase.CallAppToolInput) (*usecase.AppToolOutput, error)
}

// ToolHandler は、道具のサーバーからの呼出しを受ける、中核の HTTP の受け口（127.0.0.1 だけで開く）。
type ToolHandler struct {
	tools appToolCaller
}

// NewToolHandler は ToolHandler を作る。
func NewToolHandler(tools appToolCaller) *ToolHandler {
	return &ToolHandler{tools: tools}
}

// ServeHTTP は、POST /tools/call の呼出しを usecase に渡し、MCP の tools/call の結果の形の JSON で答える。
// 断るときも本文の無い答えにせず、isError の結果を 200 で返す（設計書のエラーと終了値）。
func (h *ToolHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != toolCallPath {
		http.NotFound(w, r)

		return
	}

	writeResult(w, h.call(r))
}

func (h *ToolHandler) call(r *http.Request) toolCallResult {
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxToolCall))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return errorResult(usecase.AppToolCodeInvalidArgument, reasonTooLarge)
		}

		return errorResult(usecase.AppToolCodeInvalidArgument, err.Error())
	}

	var req toolCallRequest
	if json.Unmarshal(body, &req) != nil {
		return errorResult(usecase.AppToolCodeInvalidArgument, reasonNotJSON)
	}

	in := inputOf(req)
	in.Key, _ = strings.CutPrefix(r.Header.Get("Authorization"), bearerPrefix)

	out, err := h.tools.Call(r.Context(), in)
	if err != nil {
		message := err.Error()
		if step, ok := errors.AsType[*usecase.StepError](err); ok {
			message = step.Output
		}

		return errorResult(usecase.AppToolErrorCode(err), message)
	}

	res := toolCallResult{Content: make([]toolContent, 0, len(out.Content))}
	for _, c := range out.Content {
		if len(c.Image) > 0 {
			res.Content = append(res.Content, toolContent{
				Type: "image", Data: base64.StdEncoding.EncodeToString(c.Image), MimeType: "image/jpeg",
			})
		} else {
			res.Content = append(res.Content, toolContent{Type: "text", Text: c.Text})
		}
	}

	return res
}

// inputOf は、呼出しを usecase の入力にする。引数はキーごとに読み、型の違うキーは、無いもの（数は0、文字列は省いてよい
// scenes だけ空）として渡し、要る道具でだけ domain の検査で断らせる（未知のキーと使わない引数は無視する）。
func inputOf(req toolCallRequest) usecase.CallAppToolInput {
	var args map[string]json.RawMessage
	//nolint:errcheck // 引数が object でなければ、引数が無いものとして道具ごとの検査で断る
	_ = json.Unmarshal(req.Arguments, &args)

	in := usecase.CallAppToolInput{RequestID: req.RequestID, Tool: req.Tool}
	in.Section = stringArg(args, "section")
	in.Deck = stringArg(args, "deck")
	in.Title = stringArg(args, "title")
	in.SSML = stringArg(args, "ssml")
	in.Text = stringArg(args, argText)
	in.Out = stringArg(args, argOut)

	if raw, ok := args["scenes"]; ok {
		in.Scenes = stringArg(args, "scenes")
		if in.Scenes == nil && string(raw) != jsonNull {
			empty := ""
			in.Scenes = &empty
		}
	}

	if raw, ok := args["page"]; ok && string(raw) != jsonNull {
		var page int64
		if json.Unmarshal(raw, &page) != nil {
			page = 0
		}

		in.Page = &page
	}

	return in
}

func stringArg(args map[string]json.RawMessage, key string) *string {
	var s string
	if raw, ok := args[key]; !ok || json.Unmarshal(raw, &s) != nil || string(raw) == jsonNull {
		return nil
	}

	return &s
}

func writeResult(w http.ResponseWriter, res toolCallResult) {
	w.Header().Set("Content-Type", "application/json")
	//nolint:errcheck // 道具のサーバーとの接続が切れていれば、返す先が無い
	_ = json.NewEncoder(w).Encode(res)
}
