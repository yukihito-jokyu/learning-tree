package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/coder/websocket"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

const (
	// typeOp は取り次ぎ役が渡すスマホの操作、typeOpResult はその答え（設計書の「取り次ぎ役との常時の接続（PC）」）。
	typeOp       = "op"
	typeOpResult = "op_result"

	// op_result の outcome。「スマホの操作を取り次ぐ」の応答の名前のうち PC が決めるもの（人が決めた（2026-12-09、PR #260 の質問で答えた））。
	outcomeSuccess      = "success"
	outcomeRejected     = "rejected"
	outcomeUnauthorized = "unauthorized"

	// opPageSize は、取り次ぎを通す一覧の1回の件数（設計書の「記録を読み取る」の最大サイズ。1通を1MiB以下に保つ）。
	opPageSize = 100

	// opCodeInvalidInput は、op の中身の形の誤り。opCodeInternal は、境界の表にない誤り（画面の fallbackInternal と同じ。
	// 表にない誤りを INTERNAL で返すのは人が決めた（2026-12-09、PR #260 の質問で答えた））。
	opCodeInvalidInput = "INVALID_INPUT"
	opCodeInternal     = "INTERNAL"
)

// deviceAuthorizer は、op を送ってきたスマホが PC の devices で paired かを確かめる usecase。
type deviceAuthorizer interface {
	Authorize(ctx context.Context, in usecase.AuthorizeDeviceInput) error
}

// projectLister は、プロジェクトの一覧を読む usecase（設計書の「記録を読み取る」の op=projects）。
type projectLister interface {
	List(ctx context.Context) (*usecase.ProjectListOutput, error)
}

// videoLister は、プロジェクトの動画の一覧を読む usecase（設計書の「記録を読み取る」の op=map）。
type videoLister interface {
	List(ctx context.Context, in usecase.ListVideoInput) (*usecase.VideoListOutput, error)
}

// Ops は、スマホの操作（op）に答える usecase。画面と同じ usecase を、wails のサービスを通さずに呼ぶ（pc-implement の rules 6）。
// ほかの op は、ここに usecase を足し、opHandlers に行を足す。
type Ops struct {
	Devices   deviceAuthorizer
	Projects  projectLister
	Videos    videoLister
	Templates templateLister
	Requests  requestCreator
	Queue     queueOperator
	Fixes     videoFixer
	// SelfUnpair は、スマホが自分を外す op（#261）
	SelfUnpair selfUnpairer
}

// opMessage は、取り次ぎ役が渡すスマホの操作（設計書の op。id・device_id・op・payload・client_request_id）。
// client_request_id は作成の op だけが持ち、ほかの op では null。
type opMessage struct {
	ID              string          `json:"id"`
	DeviceID        string          `json:"device_id"`
	Op              string          `json:"op"`
	Payload         json.RawMessage `json:"payload"`
	ClientRequestID *string         `json:"client_request_id"`
}

// fieldError は、payload の項目の誤り。field は不合格の項目のパス。
type fieldError struct{ field string }

func (e *fieldError) Error() string { return "relay: invalid op field " + e.field }

// opHandler は、1つの op に答える。m の payload は確かめる前の中身で、答えは result にそのまま入れる値。
type opHandler func(ctx context.Context, ops Ops, m opMessage) (any, error)

// opHandlers は、op ごとの答え方（設計書の「スマホの操作を取り次ぐ」の op。名前は naming.md 1.7）。
// 表に無い op（設計書にあってまだ作っていないものを含む）は INVALID_INPUT（field=op）で断る（人が決めた（2026-12-09、PR #260 の質問で答えた））。
var opHandlers = map[string]opHandler{
	"list_projects":  listProjects,
	"list_videos":    listVideos,
	"list_templates": listTemplates,
	"create_request": createRequest,
	"list_queue":     listQueue,
	"cancel_request": cancelRequest,
	"retry_request":  retryRequest,
	// 手直しの op（#80）
	"get_fix_content": getFixContent,
	"save_fix":        saveFix,
	// スマホが自分を外す op（#261）
	"unpair_self": unpairSelf,
}

// serveOp は、取り次ぎ役が渡したスマホの操作 raw に答え、同じ id の op_result を s で返す。読みを止めないよう、別の goroutine で呼ぶ
// （coder/websocket の Conn は Read のほかを並行に呼べる）。検査順は設計書のとおり、スマホの鍵（PC）、op、op ごとの境界の検査の順。
func (c *Client) serveOp(ctx context.Context, s *session, raw []byte) {
	var m opMessage
	if json.Unmarshal(raw, &m) != nil || m.ID == "" {
		// id が読めなければ答える先が無い。取り次ぎ役は15秒の後に RESULT_UNKNOWN を返す
		return
	}

	answer := c.answerOp(ctx, m)
	// 接続が終わって ctx が止まった操作は、答えを送らない（送る先の接続はもう無い）
	if ctx.Err() != nil {
		return
	}

	answer["type"] = typeOpResult
	answer["id"] = m.ID

	data, err := json.Marshal(answer)
	if err != nil {
		return
	}

	//nolint:errcheck // 送れなければ接続が終わっている。取り次ぎ役は RESULT_UNKNOWN を返し、スマホは読み直す
	s.conn.Write(ctx, websocket.MessageText, data)
}

// answerOp は、op_result の type と id を除いた中身を作る。
func (c *Client) answerOp(ctx context.Context, m opMessage) map[string]any {
	if err := c.ops.Devices.Authorize(ctx, usecase.AuthorizeDeviceInput{DeviceID: m.DeviceID}); err != nil {
		// スマホに鍵を消させる unauthorized は、PC で外したスマホだけに返す。行が無いスマホ（PC が記録できなかったスマホ）は
		// rejected の DEVICE_NOT_FOUND にする（unauthorized は人が決めた（2026-12-09、PR #260 の質問で答えた）。
		// 行が無いときの扱いも人が決めた（2026-12-09、PR #260 の質問で答えた））
		if errors.Is(err, device.ErrRevoked) {
			return map[string]any{keyOutcome: outcomeUnauthorized}
		}

		return rejectedAnswer(err)
	}

	handle, ok := opHandlers[m.Op]
	if !ok {
		return rejectedAnswer(&fieldError{field: "op"})
	}

	result, err := handle(ctx, c.ops, m)
	if err != nil {
		return rejectedAnswer(err)
	}

	return map[string]any{keyOutcome: outcomeSuccess, "result": result}
}

// rejectedAnswer は、断った答えを作る。項目の誤りは INVALID_INPUT と field、ほかは画面と同じ境界のコード（usecase.DescribeError）にする。
func rejectedAnswer(err error) map[string]any {
	if fe, ok := errors.AsType[*fieldError](err); ok {
		return map[string]any{
			keyOutcome: outcomeRejected,
			"code":     opCodeInvalidInput,
			"detail":   map[string]string{"field": fe.field},
		}
	}

	info, _ := usecase.DescribeError(err, opCodeInternal)

	return map[string]any{keyOutcome: outcomeRejected, "code": info.Code, "detail": detailOf(info)}
}

// detailOf は、境界のコードの補足（画面の AppError と同じ項目）を、設計書の detail に snake_case で入れる。補足が無ければ nil
// （#77 の取り消しやもう一度試すで、STATE_CONFLICT の今の状態をスマホへ渡すため。人が決めた（2026-12-09、PR #260 の質問で答えた））。
// STATE_CONFLICT の current_state は、画面と同じく今の状態が無くても null で入れる。
func detailOf(info usecase.ErrorInfo) map[string]any {
	detail := map[string]any{}
	if info.Code == "STATE_CONFLICT" {
		detail["current_state"] = info.CurrentState
	}

	if info.Reason != "" {
		detail["reason"] = info.Reason
	}

	if len(info.Names) > 0 {
		detail["names"] = info.Names
	}

	if len(info.ProjectNames) > 0 {
		detail["project_names"] = info.ProjectNames
	}

	if info.Seconds != nil {
		detail["seconds"] = *info.Seconds
	}

	if len(detail) == 0 {
		return nil
	}

	return detail
}

// listPage は、一覧の1回分と続きの位置（設計書の「記録を読み取る」の next_cursor。続きが無ければ null）。
type listPage[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

// pageOf は、items を start の位置から opPageSize 件に切る。start は前の答えの next_cursor（十進の位置）を readCursor で読んだもの。
func pageOf[T any](items []T, start int) listPage[T] {
	start = min(start, len(items))
	end := min(start+opPageSize, len(items))
	page := listPage[T]{Items: items[start:end]}

	if end < len(items) {
		next := strconv.Itoa(end)
		page.NextCursor = &next
	}

	return page
}

// keyOutcome は、op_result の答えの種類の項目の名前。jsonNull は、payload の項目の null。
const (
	keyOutcome = "outcome"
	jsonNull   = "null"
	// fieldProjectID は、list_videos と create_request のプロジェクトの項目。
	fieldProjectID = "project_id"
)

// readPayload は、payload を項目ごとに読む。allowed にない項目は、名前の順で最初のものを field にして断る
// （設計書の「記録を読み取る」の要求の欠落と未知項目）。
func readPayload(raw json.RawMessage, allowed ...string) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return nil, &fieldError{field: "payload"}
	}

	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if !slices.Contains(allowed, key) {
			return nil, &fieldError{field: key}
		}
	}

	return fields, nil
}

// readString は、必須の文字列の項目を読む。
func readString(fields map[string]json.RawMessage, name string) (string, error) {
	var value string
	if raw, ok := fields[name]; !ok || json.Unmarshal(raw, &value) != nil || string(raw) == jsonNull {
		return "", &fieldError{field: name}
	}

	return value, nil
}

// readCursor は、cursor を読み、続きの位置を返す。無いか null なら0（始めから）、ほかは0以上の十進の文字列だけを受ける。
func readCursor(fields map[string]json.RawMessage) (int, error) {
	raw, ok := fields["cursor"]
	if !ok || string(raw) == jsonNull {
		return 0, nil
	}

	var cursor string
	if json.Unmarshal(raw, &cursor) != nil {
		return 0, &fieldError{field: "cursor"}
	}

	n, err := strconv.Atoi(cursor)
	if err != nil || n < 0 || strconv.Itoa(n) != cursor {
		return 0, &fieldError{field: "cursor"}
	}

	return n, nil
}

// projectItem は、list_projects の1件（スマホのプロジェクトの一覧に要る列。人が決めた（2026-12-09、PR #260 の質問で答えた））。
// default_root_template_id・default_derive_template_id は、スマホの頼む画面のテンプレートの初めの選択に使うプロジェクトの既定で、
// 選んでいなければ null（PC の画面の頼むモーダルと同じ決め方にするため。人が決めた（2026-12-10、PR #270 の質問で答えた））。
type projectItem struct {
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	Description             string  `json:"description"`
	VideoCount              int     `json:"video_count"`
	Making                  bool    `json:"making"`
	DefaultRootTemplateID   *string `json:"default_root_template_id"`
	DefaultDeriveTemplateID *string `json:"default_derive_template_id"`
}

// listProjects は、プロジェクトを最近開いた順に返す（設計書の「記録を読み取る」の op=projects）。payload は cursor だけ。
func listProjects(ctx context.Context, ops Ops, m opMessage) (any, error) {
	fields, err := readPayload(m.Payload, "cursor")
	if err != nil {
		return nil, err
	}

	cursor, err := readCursor(fields)
	if err != nil {
		return nil, err
	}

	out, err := ops.Projects.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	page := pageOf(out.Items, cursor)

	items := make([]projectItem, 0, len(page.Items))
	for _, p := range page.Items {
		item, err := newProjectItem(ctx, ops, p)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return listPage[projectItem]{Items: items, NextCursor: page.NextCursor}, nil
}

// newProjectItem は、プロジェクトの1件に、デザインの「動画 N本」と「作成中」の札に要る数を足す。video_count は削除していない
// 動画の本数、making は作成中の動画が1本でもあるか（失敗した作成中は「作成中」にしない）。数と札は人が決めた（2026-12-09、
// PR #260 の質問で答えた）。数え方も人が決めた（2026-12-09、PR #260 の質問で答えた）。
func newProjectItem(ctx context.Context, ops Ops, p usecase.ProjectOutput) (projectItem, error) {
	videos, err := ops.Videos.List(ctx, usecase.ListVideoInput{ProjectID: p.ID})
	if err != nil {
		return projectItem{}, fmt.Errorf("list videos of %s: %w", p.ID, err)
	}

	item := projectItem{
		ID:                      p.ID,
		Name:                    p.Name,
		Description:             p.Description,
		VideoCount:              len(videos.Items),
		DefaultRootTemplateID:   nullIfEmpty(p.DefaultRootTemplateID),
		DefaultDeriveTemplateID: nullIfEmpty(p.DefaultDeriveTemplateID),
	}
	for _, v := range videos.Items {
		if v.State == "making" && !v.Failed {
			item.Making = true
		}
	}

	return item, nil
}

// videoItem は、list_videos の1件（設計書の「記録を読み取る」の op=map の項目のうち、スマホの動画の一覧と動画の画面に要るもの。
// youtube_video_id は、今の内容の版が YouTube に限定公開で上がっていれば、その動画の ID。人が決めた（2026-12-09、PR #260 の質問で答えた））。
// reflect は、公開中か反映中のプロジェクトで、今の内容の版を埋め込めず次の反映で載る動画の理由で、手直しした動画は fixed、
// 最後の反映の後にできた動画は new、それ以外は null（この2つの動画に反映の文を出すことは人が決めた（2026-12-12、#306 の質問で答えた）。
// 項目と値の名前は作業役の案（人の確認待ち、#306））。
type videoItem struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	State          string  `json:"state"`
	ParentVideoID  *string `json:"parent_video_id"`
	CutTimeMs      *int64  `json:"cut_time_ms"`
	Term           *string `json:"term"`
	DurationMs     int64   `json:"duration_ms"`
	Depth          int     `json:"depth"`
	Failed         bool    `json:"failed"`
	YouTubeVideoID *string `json:"youtube_video_id"`
	Reflect        *string `json:"reflect"`
}

// listVideos は、プロジェクトの削除していない動画を、親の下に派生が続く順（深さ優先、兄弟は作った順）で返す
// （設計書の「記録を読み取る」の op=map。payload は project_id と cursor）。
func listVideos(ctx context.Context, ops Ops, m opMessage) (any, error) {
	fields, err := readPayload(m.Payload, fieldProjectID, "cursor")
	if err != nil {
		return nil, err
	}

	projectID, err := readString(fields, fieldProjectID)
	if err != nil {
		return nil, err
	}

	cursor, err := readCursor(fields)
	if err != nil {
		return nil, err
	}

	out, err := ops.Videos.List(ctx, usecase.ListVideoInput{ProjectID: projectID})
	if err != nil {
		return nil, fmt.Errorf("list videos: %w", err)
	}

	return pageOf(treeOrder(out.Items), cursor), nil
}

// treeOrder は、作った順の動画を、親の下に派生が続く順に並べ、深さを付ける。親が一覧に無い動画は元の動画と同じ深さ0にする。
func treeOrder(videos []usecase.VideoOutput) []videoItem {
	known := make(map[string]bool, len(videos))
	for _, v := range videos {
		known[v.ID] = true
	}

	children := map[string][]usecase.VideoOutput{}

	var roots []usecase.VideoOutput

	for _, v := range videos {
		if v.ParentVideoID == "" || !known[v.ParentVideoID] {
			roots = append(roots, v)

			continue
		}

		children[v.ParentVideoID] = append(children[v.ParentVideoID], v)
	}

	items := make([]videoItem, 0, len(videos))

	var walk func(v usecase.VideoOutput, depth int)

	walk = func(v usecase.VideoOutput, depth int) {
		items = append(items, newVideoItem(v, depth))
		for _, child := range children[v.ID] {
			walk(child, depth+1)
		}
	}

	for _, root := range roots {
		walk(root, 0)
	}

	return items
}

func newVideoItem(v usecase.VideoOutput, depth int) videoItem {
	item := videoItem{
		ID:         v.ID,
		Title:      v.Title,
		State:      v.State,
		DurationMs: v.DurationMs,
		Depth:      depth,
		Failed:     v.Failed,
	}

	if v.ParentVideoID != "" {
		item.ParentVideoID = &v.ParentVideoID
		item.CutTimeMs = &v.CutTimeMs
		item.Term = &v.Term
	}

	if v.YouTubeVideoID != "" {
		item.YouTubeVideoID = &v.YouTubeVideoID
	}

	if v.Reflect != "" {
		item.Reflect = &v.Reflect
	}

	return item
}
