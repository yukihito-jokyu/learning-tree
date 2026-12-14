package wails

import (
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// UpdateAppSettingRequest は設定を1つ保存するときの入力。
type UpdateAppSettingRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// AppSettingResponse は画面に返す設定の1つ。
type AppSettingResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// AppSettingListResponse は画面に返す設定の一覧。
type AppSettingListResponse struct {
	Items []AppSettingResponse `json:"items"`
}

func newAppSettingResponse(out usecase.AppSettingOutput) AppSettingResponse {
	return AppSettingResponse{Key: out.Key, Value: out.Value}
}

// CreateProjectRequest はプロジェクトを作るときの入力。
// DefaultRootTemplateID と DefaultDeriveTemplateID は種類ごとの既定のテンプレートで、null は選んでいない。
// Voice は声の参照で、null は選んでいない（既定の声にする。設計書の voice の「無しなら app_settings.default_voice」）。
type CreateProjectRequest struct {
	Name                    string  `json:"name"`
	Description             *string `json:"description"`
	DefaultRootTemplateID   *string `json:"defaultRootTemplateId"`
	DefaultDeriveTemplateID *string `json:"defaultDeriveTemplateId"`
	Voice                   *string `json:"voice"`
}

// CreateProjectResponse は画面に返す、作ったプロジェクトの ID と版（設計書の「プロジェクトを作る・直す」の success の項目）。
// 一覧の1件（ProjectResponse）と項目が違うので、動詞を付けて分ける（rules 4.2）。
type CreateProjectResponse struct {
	ProjectID string `json:"projectId"`
	Revision  int64  `json:"revision"`
}

// UpdateProjectRequest はプロジェクトの名前・説明・既定のテンプレートを直すときの入力。ExpectedRevision は画面が持っている版。
// DefaultRootTemplateID と DefaultDeriveTemplateID は種類ごとの既定のテンプレートで、null は選んでいない。声はまだ受けない。
type UpdateProjectRequest struct {
	ProjectID               string  `json:"projectId"`
	Name                    string  `json:"name"`
	Description             *string `json:"description"`
	DefaultRootTemplateID   *string `json:"defaultRootTemplateId"`
	DefaultDeriveTemplateID *string `json:"defaultDeriveTemplateId"`
	ExpectedRevision        int64   `json:"expectedRevision"`
}

// UpdateProjectResponse は画面に返す、直したプロジェクトの ID と保存後の版（設計書の「プロジェクトを作る・直す」の success の項目）。
type UpdateProjectResponse struct {
	ProjectID string `json:"projectId"`
	Revision  int64  `json:"revision"`
}

// PreviewDeleteProjectRequest は、プロジェクトを削除する前に本数を数えるときの入力（設計書の「プロジェクトを削除する」の confirm=false）。
// confirm の値で答えの形が変わるので、op の値ごとに関数を分ける決まりにならって、confirm の値ごとに関数を分ける。
type PreviewDeleteProjectRequest struct {
	ProjectID string `json:"projectId"`
}

// PreviewDeleteProjectResponse は画面に返す、削除すると一緒に消える本数（設計書の「プロジェクトを削除する」の preview の項目）。
type PreviewDeleteProjectResponse struct {
	RootCount    int64 `json:"rootCount"`
	DerivedCount int64 `json:"derivedCount"`
}

// DeleteProjectRequest はプロジェクトを削除するときの入力（設計書の「プロジェクトを削除する」の confirm=true）。
type DeleteProjectRequest struct {
	ProjectID string `json:"projectId"`
}

// DeleteProjectResponse は、プロジェクトを削除した結果。Deleting は、公開中だったので YouTube の動画を非公開にし終えるまで
// 削除中にしたか（false なら消し終えた。人が決めた（2026-12-09、#259 の質問で答えた）削除中の状態を、画面の知らせの文に使う）。
type DeleteProjectResponse struct {
	Deleting bool `json:"deleting"`
}

// ProjectResponse は画面に返すプロジェクトの一覧の1件（設計書の「記録を読み取る」の op=projects の、表示に要る列）。
// 一覧の画面から直すので、直すときに送る版（revision）と、直すモーダルの初めの値の既定のテンプレートも入れる。
// DefaultRootTemplateID と DefaultDeriveTemplateID は、選んでいなければ null。
type ProjectResponse struct {
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	Description             string  `json:"description"`
	DefaultRootTemplateID   *string `json:"defaultRootTemplateId"`
	DefaultDeriveTemplateID *string `json:"defaultDeriveTemplateId"`
	Revision                int64   `json:"revision"`
	CreatedAt               int64   `json:"createdAt"`
	OpenedAt                int64   `json:"openedAt"`
}

// ProjectListResponse は画面に返すプロジェクトの一覧。最近開いた順に並ぶ。
type ProjectListResponse struct {
	Items []ProjectResponse `json:"items"`
}

func newProjectResponse(out usecase.ProjectOutput) ProjectResponse {
	return ProjectResponse{
		ID:                      out.ID,
		Name:                    out.Name,
		Description:             out.Description,
		DefaultRootTemplateID:   nilIfEmpty(out.DefaultRootTemplateID),
		DefaultDeriveTemplateID: nilIfEmpty(out.DefaultDeriveTemplateID),
		Revision:                out.Revision,
		CreatedAt:               out.CreatedAt.UnixMilli(),
		OpenedAt:                out.OpenedAt.UnixMilli(),
	}
}

// millisOrNil は、時刻を UTC のミリ秒にする。ゼロの値は null にする。
func millisOrNil(t time.Time) *int64 {
	if t.IsZero() {
		return nil
	}

	ms := t.UnixMilli()

	return &ms
}

// nilIfEmpty は、空の文字列を null にする。
func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func newProjectListResponse(out *usecase.ProjectListOutput) ProjectListResponse {
	res := ProjectListResponse{Items: make([]ProjectResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		res.Items = append(res.Items, newProjectResponse(item))
	}

	return res
}

// CreateRequestRequest は、作成キューに入れる依頼を作るときの入力（設計書の「作成キューに入れる依頼を作る」）。
// 今受ける kind は root（元の動画）・derive（派生）・instruct_fix（指示での手直し）。
// title・description は root だけ、parentVideoId・cutTimeMs・term は derive だけ、videoId・instruction は instruct_fix だけで使う。
// 使わない kind では空（cutTimeMs は null）にする。
// device_id と client_request_id は「スマホの操作を取り次ぐ」が付けるもので、PC の画面からは送らない。
type CreateRequestRequest struct {
	Kind          string `json:"kind"`
	ProjectID     string `json:"projectId"`
	TemplateID    string `json:"templateId"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	ParentVideoID string `json:"parentVideoId"`
	CutTimeMs     *int64 `json:"cutTimeMs"`
	Term          string `json:"term"`
	// VideoID は指示での手直しで直す完了の動画の ID、Instruction は直したいこと
	VideoID     string  `json:"videoId"`
	Instruction string  `json:"instruction"`
	Agent       *string `json:"agent"`
	// Model は作成の AI のモデルの値。null は「指定しない」（作成の AI の既定のモデル）
	Model *string `json:"model"`
}

// CreateRequestResponse は、作った依頼と動画の ID。
type CreateRequestResponse struct {
	RequestID string `json:"requestId"`
	VideoID   string `json:"videoId"`
}

// RequestResponse は画面に返す作成キューの依頼の1件（設計書の「記録を読み取る」の op=queue の依頼）。
// 各依頼に作成の AI を示し、選んだ依頼の指示文を見せるので、agent と instruction も入れる（画面の「作成キュー」）。
// device_name はスマホから頼めるようにする issue で足す。agent・instruction・errorSummary は、無ければ null。
// stage（script・voice・export のどれか）・startedAt・lastLine は作成中の依頼だけに、resetAt は待ちの依頼の作成の AI が
// 利用の上限に当たっているときだけに入れ、ほかは null（設計書の op=queue の stage・started_at と、PC の画面の最後の1行と戻る時刻）。
type RequestResponse struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"`
	State         string  `json:"state"`
	Title         string  `json:"title"`
	QueuePosition int64   `json:"queuePosition"`
	Revision      int64   `json:"revision"`
	Origin        string  `json:"origin"`
	Agent         *string `json:"agent"`
	// Model は作成の AI のモデルの値。null は「指定しない」
	Model        *string `json:"model"`
	Instruction  *string `json:"instruction"`
	ErrorSummary *string `json:"errorSummary"`
	CreatedAt    int64   `json:"createdAt"`
	Stage        *string `json:"stage"`
	// StartedAt は処理役が取り出した日時（UTC のミリ秒）
	StartedAt *int64  `json:"startedAt"`
	LastLine  *string `json:"lastLine"`
	// ResetAt は上限が戻る日時（UTC のミリ秒）
	ResetAt *int64 `json:"resetAt"`
}

// RequestListResponse は画面に返す作成キューの依頼の一覧。取り消し済みを除き、待ちの並びの順に並ぶ。
type RequestListResponse struct {
	Items []RequestResponse `json:"items"`
}

func newRequestListResponse(out *usecase.RequestListOutput) RequestListResponse {
	res := RequestListResponse{Items: make([]RequestResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		res.Items = append(res.Items, RequestResponse{
			ID:            item.ID,
			Kind:          item.Kind,
			State:         item.State,
			Title:         item.Title,
			QueuePosition: item.QueuePosition,
			Revision:      item.Revision,
			Origin:        item.Origin,
			Agent:         nilIfEmpty(item.Agent),
			Model:         nilIfEmpty(item.Model),
			Instruction:   nilIfEmpty(item.Instruction),
			ErrorSummary:  nilIfEmpty(item.ErrorSummary),
			CreatedAt:     item.CreatedAt.UnixMilli(),
			Stage:         nilIfEmpty(item.Stage),
			StartedAt:     millisOrNil(item.StartedAt),
			LastLine:      nilIfEmpty(item.LastLine),
			ResetAt:       millisOrNil(item.ResetAt),
		})
	}

	return res
}

// ReorderRequestRequest は、待ちの依頼の順番を隣の待ちの依頼と入れ替えるときの入力
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=move）。ExpectedRevision は画面が持っている版、Direction は up か down。
type ReorderRequestRequest struct {
	RequestID        string `json:"requestId"`
	ExpectedRevision int64  `json:"expectedRevision"`
	Direction        string `json:"direction"`
}

// ReorderRequestResponse は、並べ替えた依頼の版と新しい待ちの並び。
type ReorderRequestResponse struct {
	Revision      int64 `json:"revision"`
	QueuePosition int64 `json:"queuePosition"`
}

// UpdateRequestRequest は、待ちの依頼の指示文の写しを置き換えるときの入力
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=edit_instruction）。ExpectedRevision は画面が持っている版。
type UpdateRequestRequest struct {
	RequestID        string `json:"requestId"`
	ExpectedRevision int64  `json:"expectedRevision"`
	Instruction      string `json:"instruction"`
}

// UpdateRequestResponse は、指示文を直した依頼の版と待ちの並び。
type UpdateRequestResponse struct {
	Revision      int64 `json:"revision"`
	QueuePosition int64 `json:"queuePosition"`
}

// SwitchAgentRequestRequest は、待ちの依頼の作成の AI を変えるときの入力
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=set_agent）。Agent は claude_code か codex。
// ExpectedRevision は画面が持っている版。
type SwitchAgentRequestRequest struct {
	RequestID        string `json:"requestId"`
	ExpectedRevision int64  `json:"expectedRevision"`
	Agent            string `json:"agent"`
}

// SwitchAgentRequestResponse は、作成の AI を変えた依頼の版と待ちの並び。
type SwitchAgentRequestResponse struct {
	Revision      int64 `json:"revision"`
	QueuePosition int64 `json:"queuePosition"`
}

// CancelRequestRequest は、依頼を取り消すときの入力（設計書の「依頼を取り消す」の request_id）。
type CancelRequestRequest struct {
	RequestID string `json:"requestId"`
}

// CancelRequestResponse は、取り消した後の依頼の状態（設計書の canceled_now は canceled、cancel_started は canceling）。
type CancelRequestResponse struct {
	State string `json:"state"`
}

// RetryRequestRequest は、失敗した依頼をもう一度試すときの入力（設計書の「失敗した依頼をもう一度試す」の request_id）。
type RetryRequestRequest struct {
	RequestID string `json:"requestId"`
}

// RetryRequestResponse は、待ちに戻した依頼の新しい待ちの並び（設計書の success の queue_position。今の最大 + 1）。
type RetryRequestResponse struct {
	QueuePosition int64 `json:"queuePosition"`
}

// QueueControlResponse は、作成キューの運転の状態（設計書の「作成キューを止める・再開する」の応答の run_state）。
// active・stopping・stopped のどれか。
type QueueControlResponse struct {
	RunState string `json:"runState"`
}

// CreateTemplateRequest はテンプレートの空の下書きを作るときの入力（設計書の「テンプレートを作る・保存する・複製する」の op=create）。
type CreateTemplateRequest struct {
	Kind string `json:"kind"`
}

// CreateTemplateResponse は画面に返す、作った下書きの ID と版と状態（設計書の success の項目）。
type CreateTemplateResponse struct {
	TemplateID string `json:"templateId"`
	Revision   int64  `json:"revision"`
	State      string `json:"state"`
}

// UpdateTemplateRequest はテンプレートを検査して保存済みにするときの入力（設計書の op=save）。
// ExpectedRevision は画面が持っている版。
type UpdateTemplateRequest struct {
	TemplateID       string  `json:"templateId"`
	Name             string  `json:"name"`
	Description      *string `json:"description"`
	LengthLabel      *string `json:"lengthLabel"`
	Body             string  `json:"body"`
	ExpectedRevision int64   `json:"expectedRevision"`
}

// UpdateTemplateResponse は画面に返す、保存したテンプレートの ID と保存後の版と状態（設計書の success の項目）。
type UpdateTemplateResponse struct {
	TemplateID string `json:"templateId"`
	Revision   int64  `json:"revision"`
	State      string `json:"state"`
}

// UpdateDraftTemplateRequest はテンプレートの下書きを差し込む項目の検査なしで保存するときの入力（設計書の op=save_draft）。
// ExpectedRevision は画面が持っている版。
type UpdateDraftTemplateRequest struct {
	TemplateID       string  `json:"templateId"`
	Name             string  `json:"name"`
	Description      *string `json:"description"`
	LengthLabel      *string `json:"lengthLabel"`
	Body             string  `json:"body"`
	ExpectedRevision int64   `json:"expectedRevision"`
}

// UpdateDraftTemplateResponse は画面に返す、保存した下書きの ID と保存後の版と状態（設計書の success の項目）。
type UpdateDraftTemplateResponse struct {
	TemplateID string `json:"templateId"`
	Revision   int64  `json:"revision"`
	State      string `json:"state"`
}

// DuplicateTemplateRequest はテンプレートを写した下書きを作るときの入力（設計書の op=duplicate）。TemplateID は写す元。
type DuplicateTemplateRequest struct {
	TemplateID string `json:"templateId"`
}

// DuplicateTemplateResponse は画面に返す、作った写しの下書きの ID と版と状態（設計書の success の項目）。
type DuplicateTemplateResponse struct {
	TemplateID string `json:"templateId"`
	Revision   int64  `json:"revision"`
	State      string `json:"state"`
}

// DeleteTemplateRequest はテンプレートを削除するときの入力（設計書の「テンプレートを削除する」）。
type DeleteTemplateRequest struct {
	TemplateID string `json:"templateId"`
}

// ListRequestLogRequest は、ログを読む依頼の ID。
type ListRequestLogRequest struct {
	RequestID string `json:"requestId"`
}

// RequestLogResponse は画面に返す依頼のログの1行。Level は info・warn・error のどれか。
type RequestLogResponse struct {
	Seq int64 `json:"seq"`
	// At は書いた日時（UTC のミリ秒）
	At      int64  `json:"at"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

// RequestLogListResponse は画面に返す依頼のログ。書いた順に並ぶ。
type RequestLogListResponse struct {
	Items []RequestLogResponse `json:"items"`
}

func newRequestLogListResponse(out *usecase.RequestLogListOutput) RequestLogListResponse {
	res := RequestLogListResponse{Items: make([]RequestLogResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		res.Items = append(res.Items, RequestLogResponse{
			Seq:     item.Seq,
			At:      item.At.UnixMilli(),
			Level:   item.Level,
			Message: item.Message,
		})
	}

	return res
}

// TemplateResponse は画面に返すテンプレートの一覧の1件（設計書の「記録を読み取る」の op=templates の、表示に要る列）。
// 直す操作は同じ「テンプレート」の画面（ui.md）にあるので、直す欄の中身と、保存で送る版も入れる。
type TemplateResponse struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	LengthLabel string `json:"lengthLabel"`
	Body        string `json:"body"`
	State       string `json:"state"`
	Revision    int64  `json:"revision"`
	// UpdatedAt は最後に保存した日時（UTC のミリ秒）
	UpdatedAt int64 `json:"updatedAt"`
	// IsDefault は、どれかのプロジェクトの既定になっているか（ui.md の一覧の「既定」）
	IsDefault bool `json:"isDefault"`
	// UseCount は、このテンプレートを使った作成の依頼のうち、取り消し中でも取り消し済みでもないものの数（ui.md の一覧の「使った回数」）
	UseCount int64 `json:"useCount"`
}

// TemplateListResponse は画面に返すテンプレートの一覧。最後に保存した順に並ぶ。
type TemplateListResponse struct {
	Items []TemplateResponse `json:"items"`
}

func newTemplateListResponse(out *usecase.TemplateListOutput) TemplateListResponse {
	res := TemplateListResponse{Items: make([]TemplateResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		res.Items = append(
			res.Items,
			TemplateResponse{
				ID:          item.ID,
				Kind:        item.Kind,
				Name:        item.Name,
				Description: item.Description,
				LengthLabel: item.LengthLabel,
				Body:        item.Body,
				State:       item.State,
				Revision:    item.Revision,
				UpdatedAt:   item.UpdatedAt.UnixMilli(),
				IsDefault:   item.IsDefault,
				UseCount:    item.UseCount,
			},
		)
	}

	return res
}

// ReconnectAgentConnectionRequest は、つなぎ直す作成の AI（claude_code か codex）。
type ReconnectAgentConnectionRequest struct {
	Agent string `json:"agent"`
}

// AgentConnectionResponse は画面に返す、1つの作成の AI とのつながり。State は disconnected・connecting・connected、
// Reason はつながっていない理由（node_not_found・install_failed・start_failed・handshake_failed・login_required・exited）で、ほかは空。
// Models は、つないだときに読んだモデルの一覧（設計書の「記録を読み取る」の op=agent_models）。connected でないときと
// 読めなかったときは空。
type AgentConnectionResponse struct {
	Agent  string               `json:"agent"`
	State  string               `json:"state"`
	Reason string               `json:"reason"`
	Models []AgentModelResponse `json:"models"`
}

// AgentModelResponse は、作成の AI のモデルの1つ。Value は依頼と設定に持つ値、Name は画面に示す表示名。
type AgentModelResponse struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

// AgentConnectionListResponse は画面に返す、作成の AI とのつながりの一覧。
type AgentConnectionListResponse struct {
	Items []AgentConnectionResponse `json:"items"`
}

// RelayConnectionResponse は画面に返す、取り次ぎ役とのつながり。State は disconnected・connecting・connected、
// Reason はつながっていない理由（not_deployed・unauthorized・version_mismatch・replaced・failed）で、つながっているときは空。
// つなぎ直している間（connecting）は前の理由を残す。
type RelayConnectionResponse struct {
	State  string `json:"state"`
	Reason string `json:"reason"`
}

// PairingCodeResponse は画面に返す、取り次ぎ役が作ったつなぎ込みのコード（設計書の「つなぎ込みのコードを作る」の issued）。
// Code は6けたの数字の文字列、ExpiresAt は期限（取り次ぎ役の時計の UTC ミリ秒）。
type PairingCodeResponse struct {
	Code      string `json:"code"`
	ExpiresAt int64  `json:"expiresAt"`
}

// PublishPublicationRequest は、公開する・反映するの入力（公開の設計の「公開する・反映する」の project_id・scope・
// root_video_ids・viewer・new_passphrase）。
type PublishPublicationRequest struct {
	ProjectID       string   `json:"projectId"`
	Scope           string   `json:"scope"`
	RootVideoIDs    []string `json:"rootVideoIDs"`
	Viewer          string   `json:"viewer"`
	RenewPassphrase bool     `json:"renewPassphrase"`
}

// PublishPublicationResponse は、公開の処理を始めた結果（started の run_id・request_count・passphrase）。
// Passphrase は新しく作った合言葉で、作らなかったときは null。画面で1度だけ示す。
type PublishPublicationResponse struct {
	RunID        string  `json:"runId"`
	RequestCount int     `json:"requestCount"`
	Passphrase   *string `json:"passphrase"`
}

// UnpublishPublicationRequest は、公開をやめるの入力（公開の設計の「公開をやめる」の project_id）。
type UnpublishPublicationRequest struct {
	ProjectID string `json:"projectId"`
}

// UnpublishPublicationResponse は、公開をやめる処理を始めた結果（started の run_id）。
type UnpublishPublicationResponse struct {
	RunID string `json:"runId"`
}

// PublicationResponse は、Web公開の管理に出すプロジェクトごとの公開。State は公開の状態（unpublished・preparing・published・
// updating・stopping）。PageURL は公開リンクで、まだ公開していないか取り次ぎ役を配備していなければ空。LastReflectedAt は
// 最後に反映した時刻（UTC ミリ秒）で、反映していなければ null。PendingCount はまだ載っていない本数。
// StopStalled は、公開をやめている run に取り消しか失敗の依頼があり、「公開をやめる」でやり直せるか。
type PublicationResponse struct {
	ProjectID       string   `json:"projectId"`
	ProjectName     string   `json:"projectName"`
	State           string   `json:"state"`
	Scope           string   `json:"scope"`
	RootVideoIDs    []string `json:"rootVideoIDs"`
	Viewer          string   `json:"viewer"`
	HasPassphrase   bool     `json:"hasPassphrase"`
	PageURL         string   `json:"pageUrl"`
	LastReflectedAt *int64   `json:"lastReflectedAt"`
	PendingCount    int      `json:"pendingCount"`
	StopStalled     bool     `json:"stopStalled"`
}

// VoiceSelection は、使うエンジンと既定の声の選び方（設計書の「使うエンジンと既定の声を保存する」の selection）。
type VoiceSelection struct {
	Engine      string `json:"engine"`
	Voice       string `json:"voice"`
	Speaker     int64  `json:"speaker"`
	VoicevoxURL string `json:"voicevoxUrl"`
}

// SaveVoiceRequest は、使うエンジンと既定の声を保存するときの入力。
type SaveVoiceRequest struct {
	Selection VoiceSelection `json:"selection"`
}

// TryVoiceRequest は、試しに読むときの入力（設計書の「試しに読む（VoiceService.Try）」の text と selection）。
type TryVoiceRequest struct {
	Text      string         `json:"text"`
	Selection VoiceSelection `json:"selection"`
}

// TryVoiceResponse は、試しに読んだ WAV。Wav は WAV のバイト列の base64（設計書の「試しに読む」の wav。必須で NULL 不可）。
type TryVoiceResponse struct {
	Wav string `json:"wav"`
}

// VoiceEngineResponse は、local-tts の doctor のエンジンの1つ。
type VoiceEngineResponse struct {
	Engine    string `json:"engine"`
	Label     string `json:"label"`
	Installed bool   `json:"installed"`
	Model     bool   `json:"model"`
	Listening bool   `json:"listening"`
}

// VoiceResponse は、録音から作った声の1つ。CreatedAt は登録した時刻（UTC のミリ秒）で、読めなければ 0。
type VoiceResponse struct {
	Name       string  `json:"name"`
	Seconds    float64 `json:"seconds"`
	CreatedAt  int64   `json:"createdAt"`
	Transcript string  `json:"transcript"`
}

// VoicevoxSpeakerResponse は、VOICEVOX の話者の1つの声の型。Credit は YouTube の説明に入れる表記、
// NonCommercial は非営利の目的だけで使えるキャラクターか。
type VoicevoxSpeakerResponse struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Style         string `json:"style"`
	Credit        string `json:"credit"`
	NonCommercial bool   `json:"nonCommercial"`
}

// VoiceSpecResponse は、PC の性能（設計書の「声の画面の値を読む」の spec）。MemoryGiB と VRAMGiB は小数1桁の GiB で、
// 読めなかったか無いときは 0。
type VoiceSpecResponse struct {
	OS        string  `json:"os"`
	Arch      string  `json:"arch"`
	CPU       string  `json:"cpu"`
	MemoryGiB float64 `json:"memoryGiB"`
	GPU       string  `json:"gpu"`
	VRAMGiB   float64 `json:"vramGiB"`
}

// VoiceRecommendationResponse は、勧めるエンジン（設計書の「声の画面の値を読む」の recommended）。
// Clone は録音から声を作れる PC か、Reason は学習者に見せる理由の文。
type VoiceRecommendationResponse struct {
	Engine string `json:"engine"`
	Clone  bool   `json:"clone"`
	Reason string `json:"reason"`
}

// VoicePageResponse は、声の画面の値（設計書の「声の画面の値を読む」）。
type VoicePageResponse struct {
	Spec             VoiceSpecResponse           `json:"spec"`
	Recommended      VoiceRecommendationResponse `json:"recommended"`
	Selection        VoiceSelection              `json:"selection"`
	Engines          *[]VoiceEngineResponse      `json:"engines"`
	Voices           *[]VoiceResponse            `json:"voices"`
	VoicevoxVersion  string                      `json:"voicevoxVersion"`
	VoicevoxSpeakers *[]VoicevoxSpeakerResponse  `json:"voicevoxSpeakers"`
	Error            string                      `json:"error"`
}

func newVoicePageResponse(out *usecase.VoicePageOutput) VoicePageResponse {
	res := VoicePageResponse{
		Spec: VoiceSpecResponse{
			OS:        out.Spec.OS,
			Arch:      out.Spec.Arch,
			CPU:       out.Spec.CPU,
			MemoryGiB: out.Spec.MemoryGiB,
			GPU:       out.Spec.GPU,
			VRAMGiB:   out.Spec.VRAMGiB,
		},
		Recommended: VoiceRecommendationResponse{
			Engine: out.Recommended.Engine,
			Clone:  out.Recommended.Clone,
			Reason: out.Recommended.Reason,
		},
		Selection: VoiceSelection{
			Engine:      out.Selection.Engine,
			Voice:       out.Selection.Voice,
			Speaker:     out.Selection.Speaker,
			VoicevoxURL: out.Selection.VoicevoxURL,
		},
		VoicevoxVersion: out.VoicevoxVersion,
		Error:           out.Error,
	}

	if out.Engines != nil {
		engines := make([]VoiceEngineResponse, 0, len(out.Engines))
		for _, e := range out.Engines {
			engines = append(engines, VoiceEngineResponse{
				Engine: e.Engine, Label: e.Label, Installed: e.Installed, Model: e.Model, Listening: e.Listening,
			})
		}

		res.Engines = &engines
	}

	if out.Voices != nil {
		voices := make([]VoiceResponse, 0, len(out.Voices))
		for _, v := range out.Voices {
			var createdAt int64
			if !v.CreatedAt.IsZero() {
				createdAt = v.CreatedAt.UnixMilli()
			}

			voices = append(
				voices,
				VoiceResponse{Name: v.Name, Seconds: v.Seconds, CreatedAt: createdAt, Transcript: v.Transcript},
			)
		}

		res.Voices = &voices
	}

	if out.VoicevoxSpeakers != nil {
		speakers := make([]VoicevoxSpeakerResponse, 0, len(out.VoicevoxSpeakers))
		for _, s := range out.VoicevoxSpeakers {
			speakers = append(speakers, VoicevoxSpeakerResponse{
				ID: s.ID, Name: s.Name, Style: s.Style, Credit: s.Credit, NonCommercial: s.NonCommercial,
			})
		}

		res.VoicevoxSpeakers = &speakers
	}

	return res
}

// CheckRecordingRequest は、録音を確かめるときの入力（設計書の「録音を確かめる（VoiceService.CheckRecording）」）。
// Recording は録音のバイト列の base64（20MiBまで）、Ext は webm・mp4・m4a・wav・mp3・ogg・aac のどれか（先頭の . を除く）。
type CheckRecordingRequest struct {
	Recording string `json:"recording"`
	Ext       string `json:"ext"`
}

// CheckRecordingResponse は、WAV にした録音の長さ（秒。5以上30以下）。
type CheckRecordingResponse struct {
	Seconds float64 `json:"seconds"`
}

// AddVoiceRequest は、声を登録するときの入力（設計書の「声を登録する（VoiceService.Add）」）。Name は英数字・-・_の1〜40文字、
// Transcript は録音で話した内容（1〜500文字）、Recording と Ext は CheckRecordingRequest と同じ、Consent は自分の声か
// 本人の許可を得た声であることを学習者が確かめたか。
type AddVoiceRequest struct {
	Name       string `json:"name"`
	Transcript string `json:"transcript"`
	Recording  string `json:"recording"`
	Ext        string `json:"ext"`
	Consent    bool   `json:"consent"`
}

// AddVoiceResponse は、登録した声（設計書の「声を登録する」の registered）。Engine は確認の文を作ったエンジン
// （voxcpm2 か omnivoice）、Sample は確認の文の WAV のバイト列の base64。
type AddVoiceResponse struct {
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
	Engine  string  `json:"engine"`
	Sample  string  `json:"sample"`
}

// OpenProjectRequest は、PC の画面で開いたプロジェクト（設計書の「表示の記録を保存する」の op=open の project_id）。
type OpenProjectRequest struct {
	ProjectID string `json:"projectId"`
}

// ListVideoRequest は、動画の一覧を読むプロジェクト（設計書の「記録を読み取る」の op=map の project_id）。
type ListVideoRequest struct {
	ProjectID string `json:"projectId"`
}

// VideoResponse は画面に返すマップの動画の1本。op=map の項目のうち、帯のマップと再生と再生した範囲と折りたたみに要るものだけを返す
// （depth は画面が親子からたどって決める）。
// ParentVideoID・CutTimeMs・Term は派生の切り出し元で、元の動画は null。State は making・ready のどれか。
// DurationMs は作成中は 0。NeedsCutCheck は切り出し点を確かめてほしい派生か。Watched は再生した範囲を始まりの順に並べたもの。
// Failed は作成の依頼が失敗している作成中の動画か（ui.md の「ツリー」の、失敗した作成の帯に「失敗」を付ける）。
// Revision は op=map の項目の revision。題を変えるとき（「動画の題を変える」の expected_revision）に送る。
// Collapsed は op=map の項目の collapsed。この派生へ出る枝を閉じているか（閉じていれば、この派生とそこから先の派生を隠す）。
// StartImage・CutImage は op=map の項目の start_image・cut_image。持っている始まりと切り出し点の画面の画像の名前で、無ければ null。
// 名前は画像に写る中身が変わると変わるので、画面は名前を画像を読む鍵にし、画像は op=image（GetImage）で読む（人が決めた（2026-12-08、PR #221 の質問で答えた））。
// ContentRevision は op=map の項目の content_revision。動画の中身を変えると上がり、画面は開いている動画の版が上がったら再生の枠を読み直す。
// EmbedURL は、今の内容の版が YouTube に限定公開で上がっている完了の動画の、中核が 127.0.0.1 で配る埋め込みだけのページの住所
// （http://127.0.0.1:<ポート>/embed/<YouTube の動画の ID>）。無ければ null で、画面は動画の HTML を開く（設計書の判断 D014）。
type VideoResponse struct {
	ID            string                 `json:"id"`
	ParentVideoID *string                `json:"parentVideoId"`
	CutTimeMs     *int64                 `json:"cutTimeMs"`
	Term          *string                `json:"term"`
	Title         string                 `json:"title"`
	State         string                 `json:"state"`
	DurationMs    int64                  `json:"durationMs"`
	NeedsCutCheck bool                   `json:"needsCutCheck"`
	Watched       []WatchedRangeResponse `json:"watched"`
	Failed        bool                   `json:"failed"`
	Revision      int64                  `json:"revision"`
	Collapsed     bool                   `json:"collapsed"`
	StartImage    *string                `json:"startImage"`
	CutImage      *string                `json:"cutImage"`

	ContentRevision int64   `json:"contentRevision"`
	EmbedURL        *string `json:"embedUrl"`
}

// GetVideoImageRequest は、画面の画像を読む動画と種類（設計書の「記録を読み取る」の op=image の video_id と image_kind）。
// kind は start（始まり）か cut（派生の切り出し点）。
type GetVideoImageRequest struct {
	VideoID string `json:"videoId"`
	Kind    string `json:"kind"`
}

// VideoImageResponse は画面に返す画面の画像（設計書の op=image の、幅480ピクセルの JPEG を Base64 にしたもの）。
type VideoImageResponse struct {
	JPEG string `json:"jpeg"`
}

// RenameVideoRequest は、動画の題を変えるときの入力。ExpectedRevision は画面が持っている版。
type RenameVideoRequest struct {
	VideoID          string `json:"videoId"`
	Title            string `json:"title"`
	ExpectedRevision int64  `json:"expectedRevision"`
}

// RenameVideoResponse は画面に返す、題を変えた後の版（設計書の「動画の題を変える」の success の項目）。
type RenameVideoResponse struct {
	Revision int64 `json:"revision"`
}

// ExportVideoRequest は、書き出しを頼むときの入力（設計書の「書き出しを頼む」の video_id・formats）。
// formats は mp4・pptx の1〜2個。
type ExportVideoRequest struct {
	VideoID string   `json:"videoId"`
	Formats []string `json:"formats"`
}

// ExportVideoResponse は画面に返す、作った書き出しの依頼の ID（設計書の「書き出しを頼む」の success の項目）。
type ExportVideoResponse struct {
	RequestID string `json:"requestId"`
}

// ListFixContentVideoRequest は、手直しの中身を読む動画（設計書の「記録を読み取る」の op=fix_content の video_id）。
type ListFixContentVideoRequest struct {
	VideoID string `json:"videoId"`
}

// VideoFixElementResponse は画面に返す、手直しの1つの要素（設計書の「記録を読み取る」の op=fix_content の scenes の要素の
// texts・narrations の要素）。kind は text・code・narration のどれか。
type VideoFixElementResponse struct {
	ElementID string `json:"elementId"`
	Kind      string `json:"kind"`
	Value     string `json:"value"`
}

// VideoFixSceneResponse は画面に返す、手直しの1つの場面。
type VideoFixSceneResponse struct {
	SceneID    string                    `json:"sceneId"`
	Texts      []VideoFixElementResponse `json:"texts"`
	Narrations []VideoFixElementResponse `json:"narrations"`
}

// VideoFixContentResponse は画面に返す、手直しの中身（設計書の「記録を読み取る」の op=fix_content の scenes と
// content_revision）。
type VideoFixContentResponse struct {
	ContentRevision int64                   `json:"contentRevision"`
	Scenes          []VideoFixSceneResponse `json:"scenes"`
}

// VideoEditRequest は、画面で直した1つの要素（設計書の「手直しを保存する（画面で直す）」の edits の要素）。
// target は text か narration。
type VideoEditRequest struct {
	SceneID   string `json:"sceneId"`
	Target    string `json:"target"`
	ElementID string `json:"elementId"`
	Value     string `json:"value"`
}

// UpdateVideoRequest は、手直しを保存するときの入力（設計書の「手直しを保存する（画面で直す）」）。
type UpdateVideoRequest struct {
	VideoID                 string             `json:"videoId"`
	ExpectedContentRevision int64              `json:"expectedContentRevision"`
	Edits                   []VideoEditRequest `json:"edits"`
}

// UpdateVideoResponse は画面に返す、保存後の内容の版と声の作り直しの依頼の ID（文字だけの手直しなら null。設計書の
// 「手直しを保存する（画面で直す）」の success の項目）。
type UpdateVideoResponse struct {
	ContentRevision int64   `json:"contentRevision"`
	RequestID       *string `json:"requestId"`
}

// PreviewDeleteVideoRequest は、動画を削除する前に一緒に消える本数を数えるときの入力（設計書の「動画を削除する」の confirm=false）。
// confirm の値で答えの形が変わるので、プロジェクトの削除と同じく confirm の値ごとに関数を分ける。
type PreviewDeleteVideoRequest struct {
	VideoID string `json:"videoId"`
}

// PreviewDeleteVideoResponse は画面に返す、削除していない子孫の本数（設計書の「動画を削除する」の preview の項目）。
type PreviewDeleteVideoResponse struct {
	DescendantCount int64 `json:"descendantCount"`
}

// DeleteVideoRequest は、動画を削除するときの入力（設計書の「動画を削除する」の confirm=true）。
type DeleteVideoRequest struct {
	VideoID string `json:"videoId"`
}

// DeleteVideoResponse は画面に返す、削除のまとまりの ID と、対象を含む本数（設計書の「動画を削除する」の success の項目）。
type DeleteVideoResponse struct {
	DeleteGroupID string `json:"deleteGroupId"`
	DeletedCount  int64  `json:"deletedCount"`
}

// RestoreVideoRequest は、削除した動画を元に戻すときの入力（設計書の「削除した動画を元に戻す」の delete_group_id）。
type RestoreVideoRequest struct {
	DeleteGroupID string `json:"deleteGroupId"`
}

// RestoreVideoResponse は画面に返す、元に戻した本数（設計書の「削除した動画を元に戻す」の restored_count）。
type RestoreVideoResponse struct {
	RestoredCount int64 `json:"restoredCount"`
}

// ListDeletedVideoRequest は、削除した動画の一覧を読むプロジェクト（設計書の「記録を読み取る」の op=deleted_videos）。
type ListDeletedVideoRequest struct {
	ProjectID string `json:"projectId"`
}

// DeletedVideoResponse は画面に返す、元に戻せる削除のまとまりの1つ。Title は削除した動画の題、DescendantCount は一緒に削除した
// 派生の本数、RestoreDeadline は元に戻せる期限（UTC のミリ秒。今がこれより前なら元に戻せる）。
type DeletedVideoResponse struct {
	DeleteGroupID   string `json:"deleteGroupId"`
	Title           string `json:"title"`
	DescendantCount int64  `json:"descendantCount"`
	RestoreDeadline int64  `json:"restoreDeadline"`
}

// DeletedVideoListResponse は画面に返す、元に戻せる削除のまとまりの一覧。削除した時刻の新しい順に並ぶ。
type DeletedVideoListResponse struct {
	Items []DeletedVideoResponse `json:"items"`
}

func newDeletedVideoListResponse(out *usecase.DeletedVideoListOutput) DeletedVideoListResponse {
	res := DeletedVideoListResponse{Items: make([]DeletedVideoResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		res.Items = append(res.Items, DeletedVideoResponse{
			DeleteGroupID:   item.DeleteGroupID,
			Title:           item.Title,
			DescendantCount: item.DescendantCount,
			RestoreDeadline: item.RestoreDeadline.UnixMilli(),
		})
	}

	return res
}

// ReparentVideoRequest は、派生の切り出し元を付け替えるときの入力（設計書の「切り出し元を付け替える」の要求の項目）。
// NewCutTimeMs は新しい切り出し元の中の時刻（ミリ秒）。ExpectedRevision は画面が持っている版。
type ReparentVideoRequest struct {
	VideoID          string `json:"videoId"`
	NewParentVideoID string `json:"newParentVideoId"`
	NewCutTimeMs     int64  `json:"newCutTimeMs"`
	ExpectedRevision int64  `json:"expectedRevision"`
}

// ReparentVideoResponse は画面に返す、付け替えた後の版（設計書の「切り出し元を付け替える」の success の項目）。
type ReparentVideoResponse struct {
	Revision int64 `json:"revision"`
}

// VideoListResponse は画面に返すプロジェクトの動画の一覧。作った順に並ぶ。
type VideoListResponse struct {
	Items []VideoResponse `json:"items"`
}

// newVideoListResponse は、一覧を画面に返す形にする。embedRoot は埋め込みのページを配る受け口の根。
func newVideoListResponse(out *usecase.VideoListOutput, embedRoot string) VideoListResponse {
	res := VideoListResponse{Items: make([]VideoResponse, 0, len(out.Items))}
	for _, item := range out.Items {
		v := VideoResponse{
			ID:            item.ID,
			Title:         item.Title,
			State:         item.State,
			DurationMs:    item.DurationMs,
			NeedsCutCheck: item.NeedsCutCheck,
			Watched:       newWatchedRangeResponses(item.Watched),
			Failed:        item.Failed,
			Revision:      item.Revision,
			Collapsed:     item.Collapsed,

			ContentRevision: item.ContentRevision,
		}

		if item.StartImage != "" {
			v.StartImage = &item.StartImage
		}

		if item.CutImage != "" {
			v.CutImage = &item.CutImage
		}

		if item.YouTubeVideoID != "" {
			u := embedURL(embedRoot, item.YouTubeVideoID)
			v.EmbedURL = &u
		}

		if item.ParentVideoID != "" {
			v.ParentVideoID = &item.ParentVideoID
			v.CutTimeMs = &item.CutTimeMs
			v.Term = &item.Term
		}

		res.Items = append(res.Items, v)
	}

	return res
}

// UpdateWatchedRangeRequest は、再生した範囲を保存するときの入力（設計書の「表示の記録を保存する」の op=watched）。
// StartMs と EndMs は 0 が正しい値なので、欠けたときと null を 0 と見分けられるようにポインタで受け、nil は断る。
type UpdateWatchedRangeRequest struct {
	ProjectID string `json:"projectId"`
	VideoID   string `json:"videoId"`
	StartMs   *int64 `json:"startMs"`
	EndMs     *int64 `json:"endMs"`
}

// CollapseBranchRequest は、閉じる枝（設計書の「表示の記録を保存する」の op=collapse）。VideoID は枝の先の派生。
type CollapseBranchRequest struct {
	ProjectID string `json:"projectId"`
	VideoID   string `json:"videoId"`
}

// ExpandBranchRequest は、開く枝（設計書の「表示の記録を保存する」の op=expand）。VideoID は枝の先の派生。
type ExpandBranchRequest struct {
	ProjectID string `json:"projectId"`
	VideoID   string `json:"videoId"`
}

// CollapseAllBranchesRequest は、すべての枝を閉じるプロジェクト（設計書の「表示の記録を保存する」の op=collapse_all）。
type CollapseAllBranchesRequest struct {
	ProjectID string `json:"projectId"`
}

// WatchedRangeResponse は画面に返す、動画の中の再生した範囲（ミリ秒）。
type WatchedRangeResponse struct {
	StartMs int64 `json:"startMs"`
	EndMs   int64 `json:"endMs"`
}

// newWatchedRangeResponses は、再生した範囲を詰め替える。無いときも null ではなく空の配列にする。
func newWatchedRangeResponses(ranges []usecase.WatchedRangeOutput) []WatchedRangeResponse {
	res := make([]WatchedRangeResponse, 0, len(ranges))
	for _, r := range ranges {
		res = append(res, WatchedRangeResponse(r))
	}

	return res
}

// SaveClientYouTubeAccountRequest は、学習者が OS のファイルを選ぶ窓で選んだ OAuth クライアントの JSON の絶対パス。
type SaveClientYouTubeAccountRequest struct {
	Path string `json:"path"`
}

// YouTubeAccountResponse は画面に返す、YouTube のアカウントの今の状態。clientSaved は OAuth クライアントを置いたか、
// connected は更新用の鍵があるか、channelTitle はつないだチャンネルの名前（設計書の connected の channel_title）で、
// つないでいなければ空。
type YouTubeAccountResponse struct {
	ClientSaved  bool   `json:"clientSaved"`
	Connected    bool   `json:"connected"`
	ChannelTitle string `json:"channelTitle"`
}

// ConnectYouTubeAccountResponse は画面に返す、つないだ結果。previousRevokeFailed が true なら、別のチャンネルに
// つなぎ直したが前のチャンネルの許可を Google に取り消せなかったので、前の Google のアカウントの「サードパーティのアクセス」
// からも外すよう示す。
type ConnectYouTubeAccountResponse struct {
	ClientSaved          bool   `json:"clientSaved"`
	Connected            bool   `json:"connected"`
	ChannelTitle         string `json:"channelTitle"`
	PreviousRevokeFailed bool   `json:"previousRevokeFailed"`
}

// DisconnectYouTubeAccountResponse は画面に返す、アカウントを外した結果。revoked が false なら、Google に取り消しを
// 送れなかったので、Google のアカウントの「サードパーティのアクセス」からも外すよう示す。
type DisconnectYouTubeAccountResponse struct {
	Revoked bool `json:"revoked"`
}

// DeviceResponse は画面に返す、つないでいるスマホの1台。lastRequestedAt は、そのスマホが作った最後の依頼の時刻（一覧の
// 「最後の依頼」。人が決めた（2026-12-14、#341 の質問で答えた））で、依頼が無ければ null。
type DeviceResponse struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	PairedAt        int64  `json:"pairedAt"`
	LastRequestedAt *int64 `json:"lastRequestedAt"`
}

// DeviceListResponse は画面に返す、つないでいるスマホの一覧。
type DeviceListResponse struct {
	Items []DeviceResponse `json:"items"`
}

// RenameDeviceRequest は、スマホの PC での名前を変える入力（設計書の device_id と name）。
type RenameDeviceRequest struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
}

// RenameDeviceResponse は、名前を変えた結果（設計書の renamed の name）。
type RenameDeviceResponse struct {
	Name string `json:"name"`
}

// UnpairDeviceRequest は、スマホを外す入力（設計書の device_id）。
type UnpairDeviceRequest struct {
	DeviceID string `json:"deviceId"`
}

// UnpairDeviceResponse は、スマホを外した結果。already は既に外してあったこと（設計書の already）、relaySynced は
// 取り次ぎ役でも外したこと（設計書の revoked の relay_synced）。
type UnpairDeviceResponse struct {
	Already     bool `json:"already"`
	RelaySynced bool `json:"relaySynced"`
}
