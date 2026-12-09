package usecase

import (
	"errors"
	"strconv"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/agentconnection"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/collapsedbranch"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/device"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/publication"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/video"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voiceregistration"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/watchedrange"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
)

// ErrRevisionConflict は、取った後に別の変更が保存されていたことを表す。画面とスマホには errorCodes の表のコードで返す。
var ErrRevisionConflict = errors.New("usecase: revision conflict")

// ErrRequestCanceled は、学習者が作成中の依頼を取り消したことを表す。処理役が依頼の実行の ctx を止めるときの理由
// （context.Cause）にし、作成の AI のつなぎが、PC アプリの終了と見分けて待ち時間を決める（AgentSessionClient の Prompt）。
var ErrRequestCanceled = errors.New("usecase: request canceled")

// ErrParentDeleted は、依頼をもう一度試すときに、対象の動画か派生の作成の切り出し元が削除済みか無いことを表す
// （設計書の「失敗した依頼をもう一度試す」の PARENT_DELETED）。削除した動画を元に戻すときに、まとまりの最上位の動画の
// 切り出し元が削除済みか無いことも表す（設計書の「削除した動画を元に戻す」の PARENT_DELETED）。
var ErrParentDeleted = errors.New("usecase: parent deleted")

// ErrAgentOffline は、スマホからの作成の依頼で、判定に使う作成の AI とつながっていないことを表す
// （設計書の「スマホの操作を取り次ぐ」の AGENT_OFFLINE。PC の画面からの依頼は、つながっていなくても待ちに入れる）。
var ErrAgentOffline = errors.New("usecase: agent offline")

// ErrCycle は、派生の新しい切り出し元が、その派生自身か子孫であることを表す（設計書の「切り出し元を付け替える」の CYCLE）。
var ErrCycle = errors.New("usecase: cycle")

// 公開の処理の誤り（公開の設計の「公開する・反映する」と、本体の「プロジェクトを削除する」のエラーと終了値）。
var (
	// ErrYouTubeNotConnected は、YouTube のアカウントの許可が無いことを表す（YOUTUBE_NOT_CONNECTED）。
	ErrYouTubeNotConnected = errors.New("usecase: youtube not connected")
	// ErrPublicMapStale は、取り次ぎ役により新しい revision の公開の情報があり、置いた情報が無視されたことを表す
	// （公開の設計の「公開の情報を置く・消す」の stale）。PublicMapClient は、今の revision を持つ *PublicMapStaleError で返す。
	ErrPublicMapStale = errors.New("usecase: public map stale")
	// ErrPublicMapUnauthorized は、取り次ぎ役が PC の鍵が合わないと断ったことを表す（公開の設計の「公開の情報を置く・消す」の
	// UNAUTHORIZED）。配備の命令で鍵を作り直すまで、送り直しても通らない。
	ErrPublicMapUnauthorized = errors.New("usecase: public map unauthorized")
)

// codeTTSNotReady は、local-tts を使えない（展開していない・uv が無い・シェルが答えない）ときのコード。
// 設計書の声の道具（「声の道具：この依頼の声と使える声を返す」など）の TTS_NOT_READY と同じ意味なので、名前をそのまま使う。
const codeTTSNotReady = "TTS_NOT_READY"

// local-tts を使えない理由のうち、学習者に入れ方を伝えられるもの。LocalTTSClient がこれで包んで返す。
var (
	// ErrLocalTTSMissing は、local-tts がアプリのデータのフォルダにまだ無いことを表す。
	ErrLocalTTSMissing = errors.New("usecase: local-tts missing")
	// ErrUVMissing は、学習者のシェルで uv が見つからないことを表す。
	ErrUVMissing = errors.New("usecase: uv missing")
	// ErrShellNoAnswer は、学習者のシェルが uv や FFmpeg の場所を答えなかったことを表す。
	ErrShellNoAnswer = errors.New("usecase: shell gave no answer")
	// ErrVoicevoxNotRunning は、VOICEVOX ENGINE が答えないか、合成の途中で止まったことを表す。
	ErrVoicevoxNotRunning = errors.New("usecase: voicevox not running")
)

// アプリの道具の呼出しで返す誤り（設計書の「作成のAIにアプリの道具を提供する」のエラーと終了値）。
var (
	// ErrAppToolUnauthorized は、鍵か依頼の ID が今のセッションのものと合わないことを表す。
	ErrAppToolUnauthorized = errors.New("usecase: app tool unauthorized")
	// ErrAppToolNotRunning は、依頼が作成中でないことを表す。
	ErrAppToolNotRunning = errors.New("usecase: app tool request not running")
	// ErrOutsideFolder は、パスが出力先のフォルダの外を指すことを表す。
	ErrOutsideFolder = errors.New("usecase: outside output folder")
	// ErrAppToolTTSNotReady は、声の道具で local-tts の doctor が失敗したことを表す（設計書の声の道具の TTS_NOT_READY）。
	ErrAppToolTTSNotReady = errors.New("usecase: app tool local-tts not ready")
	// ErrAppToolBusy は、その動画の声を deck_voice で作成中であることを表す（設計書の「作成のAIにアプリの道具を提供する」の BUSY）。
	ErrAppToolBusy = errors.New("usecase: app tool deck_voice running")
)

// StepError は、命令が0以外で終わったか起動できなかったことを表す。Output は理由と命令の出力の末尾。
type StepError struct {
	Output string
}

func (e *StepError) Error() string { return "usecase: step failed: " + e.Output }

// FolderError は、フォルダを作れなかったことを表す。Reason は OS の返した理由。
type FolderError struct {
	Reason string
}

func (e *FolderError) Error() string { return "usecase: folder failed: " + e.Reason }

// 録音を WAV にできない理由。RecordingConverter がこれで包んで返す。
var (
	// ErrFFmpegMissing は、学習者のシェルで FFmpeg が見つからないことを表す。録音の確かめでは、シェルが答えないときも
	// CheckRecording がこれに包み替える（どちらも FFMPEG_NOT_READY）。
	ErrFFmpegMissing = errors.New("usecase: ffmpeg missing")
	// ErrRecordingUnreadable は、FFmpeg が録音を WAV にできなかった（音声でない・壊れている・60秒で終わらない）ことを表す。
	ErrRecordingUnreadable = errors.New("usecase: recording unreadable")
)

// VoiceAddError は、local-tts の voice add が失敗したか、打ち切ったか、確認の文が無かったことを表す（設計書の「声を登録する
// （VoiceService.Add）」の failed）。Reason は local-tts の出力の末尾か、打ち切った・確認の文が無いことの文で、登録の行の error と
// ログにだけ残し、画面には返さない（画面は日本語の文だけを示す。試しの読み上げと同じ扱い）。
type VoiceAddError struct {
	Reason string
}

func (e *VoiceAddError) Error() string { return "usecase: voice add failed: " + e.Reason }

// YouTube のアカウントをつなぐときの、学習者の操作で終わった結果（設計書の「YouTubeのアカウントをつなぐ」の canceled と、
// 「取りやめ、拒否、失敗を区別する」の拒否）。YouTubeClient がこれを返す。
var (
	// ErrYouTubeCanceled は、学習者がやめたか、許可を待つ時間が過ぎたことを表す。
	ErrYouTubeCanceled = errors.New("usecase: youtube canceled")
	// ErrYouTubeDenied は、学習者がブラウザーで許可しなかったことを表す。
	ErrYouTubeDenied = errors.New("usecase: youtube denied")
	// ErrYouTubeNoChannel は、許可したアカウントに YouTube のチャンネルが無いことを表す。
	ErrYouTubeNoChannel = errors.New("usecase: youtube no channel")
)

// YouTube に動画を上げるときの、送れなかった理由（公開の設計の「YouTubeに動画を上げる」の auth_error・quota_exceeded・unknown と、
// 「直さないと通らない中身」と、404 の「送信先の場所の失効」）。YouTubeUploadClient がこれを返す。
var (
	// ErrYouTubeAuthRequired は、許可が失効したか取り消されたことを表す（AUTH_REQUIRED）。
	ErrYouTubeAuthRequired = errors.New("usecase: youtube auth required")
	// ErrYouTubeQuotaExceeded は、YouTube の1日の上限に当たったことを表す（QUOTA_EXCEEDED）。
	ErrYouTubeQuotaExceeded = errors.New("usecase: youtube quota exceeded")
	// ErrYouTubeInvalidMetadata は、YouTube が題か説明文を受けなかったことを表す（INVALID_METADATA）。
	ErrYouTubeInvalidMetadata = errors.New("usecase: youtube invalid metadata")
	// ErrYouTubeUploadExpired は、再開できる送信の送信先の場所が失効したことを表す（404。最初から送り直す）。
	ErrYouTubeUploadExpired = errors.New("usecase: youtube upload expired")
	// ErrYouTubeResultUnknown は、本体を送った後に答えが届かなかったことを表す（RESULT_UNKNOWN）。
	ErrYouTubeResultUnknown = errors.New("usecase: youtube result unknown")
	// ErrYouTubeVideoNotFound は、設定を変える YouTube の動画が見つからないことを表す（公開の設計の「YouTubeの設定を変える」の
	// NOT_FOUND。YouTubeUpdateClient が返す）。
	ErrYouTubeVideoNotFound = errors.New("usecase: youtube video not found")
	// ErrYouTubeNotOwner は、つないだアカウントが設定を変える YouTube の動画の持ち主でないことを表す（videos.update の 403
	// forbidden。別のアカウントで上げた限定公開の動画。YouTubeUpdateClient が返す）。
	ErrYouTubeNotOwner = errors.New("usecase: youtube not owner")
	// ErrFileMissing は、読もうとしたファイルが無いことを表す（YouTube に上げる MP4 が消されていれば描き直す）。
	ErrFileMissing = errors.New("usecase: file missing")
)

// YouTubeError は、Google の OAuth か YouTube Data API とのやりとりに失敗したことを表す（設計書の failed）。
// Reason は失敗の理由で、鍵や応答の本文を入れない。
type YouTubeError struct {
	Reason string
}

func (e *YouTubeError) Error() string { return "usecase: youtube failed: " + e.Reason }

// 配備の命令（設計書の「取り次ぎ役と画面を配備する（配備の命令）」）が止まった理由。命令の行は、これで終了値を決める。
var (
	// ErrWranglerLogin は、wrangler にログインしていないことを表す（WRANGLER_LOGIN。何も変えていない）。
	ErrWranglerLogin = errors.New("usecase: wrangler not logged in")
	// ErrDomainNotFound は、公開の住所のゾーンが Cloudflare のアカウントに無いことを表す（DOMAIN_NOT_FOUND。何も変えていない）。
	ErrDomainNotFound = errors.New("usecase: domain not found")
	// ErrKeyringFailed は、配備の前に資格情報の保管を読めないか、relay_next を書けなかったことを表す（KEYRING_FAILED。Cloudflare は変えていない）。
	ErrKeyringFailed = errors.New("usecase: keyring failed")
)

// つなぎ込みのコードを作れなかった理由（設計書の「つなぎ込みのコードを作る」）。PairingCodeClient がこれを返す。
var (
	// ErrRelayOffline は、PC が取り次ぎ役とつながっていないことを表す（offline の RELAY_OFFLINE）。
	ErrRelayOffline = errors.New("usecase: relay offline")
	// ErrDeviceLimit は、paired のスマホが5台あり、取り次ぎ役がコードを作らなかったことを表す（device_limit の DEVICE_LIMIT）。
	ErrDeviceLimit = errors.New("usecase: device limit")
	// ErrRelayNoAnswer は、issue_code を送った後、待つ上限までに答えが来ないか、待つ間に接続が切れたことを表す
	// （設計書の切断後の扱いの「答えが届かなければ、画面は「作り直す」を示す」）。コードは「スマホの操作を取り次ぐ」の
	// 答えが届かないときと同じ RESULT_UNKNOWN にする。
	ErrRelayNoAnswer = errors.New("usecase: relay no answer")
	// ErrRelayInvalidInput は、取り次ぎ役が issue_code の形を誤りとして INVALID_INPUT を返したことを表す。PC と取り次ぎ役の
	// 版が食い違ったときに起きる。取り次ぎ役が INVALID_INPUT を返すことと、画面にも INVALID_INPUT のまま返すことと、
	// このエラーの名前は人が決めた（2026-12-09、PR #251 の質問で答えた）。
	ErrRelayInvalidInput = errors.New("usecase: relay invalid input")
)

// DeployError は、wrangler の配備が失敗したことを表す（DEPLOY_FAILED）。Output は wrangler の出力の最後の20行で、秘密の値を入れない。
type DeployError struct {
	Output string
}

func (e *DeployError) Error() string { return "usecase: deploy failed: " + e.Output }

// StateConflictError は、今の状態では操作できないことを表す。
// CurrentState は対象の今の状態の名前。対象が状態を持たないとき（プロジェクトなど）は空にし、境界では null にする。
type StateConflictError struct {
	CurrentState string
}

func (e *StateConflictError) Error() string { return "usecase: state conflict: " + e.CurrentState }

// PublicMapStaleError は、取り次ぎ役により新しい revision の公開の情報があり、置いた・消した情報が無視されたことを表す
// （公開の設計の「公開の情報を置く・消す」の stale）。Revision は、取り次ぎ役が答えた今の revision。errors.Is で
// ErrPublicMapStale と比べられる。
type PublicMapStaleError struct {
	Revision int64
}

func (e *PublicMapStaleError) Error() string {
	return ErrPublicMapStale.Error() + ": relay revision " + strconv.FormatInt(e.Revision, 10)
}

// Is は、target が ErrPublicMapStale なら true を返す。
func (*PublicMapStaleError) Is(target error) bool { return target == ErrPublicMapStale }

// ErrorInfo は、境界に返すエラーの中身。Reason は FOLDER_FAILED と YOUTUBE_FAILED、CurrentState は STATE_CONFLICT、
// Names は MISSING_PLACEHOLDER と UNKNOWN_PLACEHOLDER、ProjectNames は TEMPLATE_IS_DEFAULT、
// Seconds は VOICE_INVALID_RECORDING のうち長さが範囲の外のとき（測った長さ）だけ入る。
type ErrorInfo struct {
	Code         string
	Reason       string
	CurrentState *string
	Names        []string
	ProjectNames []string
	Seconds      *float64
}

var errorCodes = []struct {
	err  error
	code string
}{
	{err: agentconnection.ErrInvalidAgent, code: "AGENT_CONNECTION_INVALID_AGENT"},
	{err: appsetting.ErrInvalidKey, code: "APP_SETTING_INVALID_KEY"},
	{err: appsetting.ErrInvalidValue, code: "APP_SETTING_INVALID_VALUE"},
	{err: project.ErrInvalidProjectID, code: "PROJECT_INVALID_PROJECT_ID"},
	{err: project.ErrInvalidName, code: "PROJECT_INVALID_NAME"},
	{err: project.ErrInvalidDescription, code: "PROJECT_INVALID_DESCRIPTION"},
	{err: project.ErrInvalidDefaultRootTemplateID, code: "PROJECT_INVALID_DEFAULT_ROOT_TEMPLATE_ID"},
	{err: project.ErrInvalidDefaultDeriveTemplateID, code: "PROJECT_INVALID_DEFAULT_DERIVE_TEMPLATE_ID"},
	{err: project.ErrInvalidVoice, code: "PROJECT_INVALID_VOICE"},
	{err: project.ErrNotFound, code: "PROJECT_NOT_FOUND"},
	{err: template.ErrInvalidTemplateID, code: "TEMPLATE_INVALID_TEMPLATE_ID"},
	{err: template.ErrInvalidKind, code: "TEMPLATE_INVALID_KIND"},
	{err: template.ErrInvalidName, code: "TEMPLATE_INVALID_NAME"},
	{err: template.ErrInvalidDescription, code: "TEMPLATE_INVALID_DESCRIPTION"},
	{err: template.ErrInvalidLengthLabel, code: "TEMPLATE_INVALID_LENGTH_LABEL"},
	{err: template.ErrInvalidBody, code: "TEMPLATE_INVALID_BODY"},
	{err: template.ErrNotFound, code: "TEMPLATE_NOT_FOUND"},
	{err: template.ErrMissingPlaceholder, code: "MISSING_PLACEHOLDER"},
	{err: template.ErrUnknownPlaceholder, code: "UNKNOWN_PLACEHOLDER"},
	{err: request.ErrInvalidKind, code: "REQUEST_INVALID_KIND"},
	{err: request.ErrInvalidTemplateID, code: "REQUEST_INVALID_TEMPLATE_ID"},
	{err: request.ErrInvalidDescription, code: "REQUEST_INVALID_DESCRIPTION"},
	{err: request.ErrInvalidAgent, code: "REQUEST_INVALID_AGENT"},
	{err: request.ErrInvalidModel, code: "REQUEST_INVALID_MODEL"},
	{err: request.ErrInvalidRequestID, code: "REQUEST_INVALID_REQUEST_ID"},
	{err: request.ErrInvalidDirection, code: "REQUEST_INVALID_DIRECTION"},
	{err: request.ErrInvalidInstruction, code: "REQUEST_INVALID_INSTRUCTION"},
	{err: request.ErrInvalidFormats, code: "REQUEST_INVALID_FORMATS"},
	{err: request.ErrNotFound, code: "REQUEST_NOT_FOUND"},
	{err: request.ErrInvalidClientRequestID, code: "REQUEST_INVALID_CLIENT_REQUEST_ID"},
	{err: video.ErrInvalidVideoID, code: "VIDEO_INVALID_VIDEO_ID"},
	{err: video.ErrInvalidTitle, code: "VIDEO_INVALID_TITLE"},
	{err: video.ErrNotFound, code: "VIDEO_NOT_FOUND"},
	{err: video.ErrInvalidParentVideoID, code: "VIDEO_INVALID_PARENT_VIDEO_ID"},
	{err: video.ErrInvalidCutTimeMs, code: "VIDEO_INVALID_CUT_TIME_MS"},
	{err: video.ErrInvalidTerm, code: "VIDEO_INVALID_TERM"},
	{err: video.ErrInvalidDeleteGroupID, code: "VIDEO_INVALID_DELETE_GROUP_ID"},
	{err: video.ErrInvalidImageKind, code: "VIDEO_INVALID_IMAGE_KIND"},
	{err: video.ErrExpired, code: "EXPIRED"},
	{err: video.ErrInvalidExpectedContentRevision, code: "VIDEO_INVALID_EXPECTED_CONTENT_REVISION"},
	{err: video.ErrInvalidEdits, code: "VIDEO_INVALID_EDITS"},
	{err: collapsedbranch.ErrInvalidVideoID, code: "COLLAPSED_BRANCH_INVALID_VIDEO_ID"},
	{err: watchedrange.ErrInvalidStartMs, code: "WATCHED_RANGE_INVALID_START_MS"},
	{err: watchedrange.ErrInvalidEndMs, code: "WATCHED_RANGE_INVALID_END_MS"},
	{err: voice.ErrInvalidRecording, code: "VOICE_INVALID_RECORDING"},
	{err: voice.ErrInvalidExt, code: "VOICE_INVALID_EXT"},
	{err: ErrFFmpegMissing, code: "FFMPEG_NOT_READY"},
	{err: voice.ErrInvalidSelectionEngine, code: "VOICE_INVALID_SELECTION_ENGINE"},
	{err: voice.ErrInvalidSelectionVoice, code: "VOICE_INVALID_SELECTION_VOICE"},
	{err: voice.ErrInvalidSelectionSpeaker, code: "VOICE_INVALID_SELECTION_SPEAKER"},
	{err: voice.ErrInvalidSelectionVoicevoxURL, code: "VOICE_INVALID_SELECTION_VOICEVOX_URL"},
	{err: voice.ErrInvalidText, code: "VOICE_INVALID_TEXT"},
	{err: voiceregistration.ErrInvalidName, code: "VOICE_REGISTRATION_INVALID_NAME"},
	{err: voiceregistration.ErrInvalidTranscript, code: "VOICE_REGISTRATION_INVALID_TRANSCRIPT"},
	{err: voiceregistration.ErrInvalidConsent, code: "VOICE_REGISTRATION_INVALID_CONSENT"},
	{err: ErrLocalTTSMissing, code: codeTTSNotReady},
	{err: ErrUVMissing, code: codeTTSNotReady},
	{err: ErrShellNoAnswer, code: codeTTSNotReady},
	{err: ErrVoicevoxNotRunning, code: "VOICEVOX_NOT_RUNNING"},
	{err: template.ErrTemplateIsDefault, code: "TEMPLATE_IS_DEFAULT"},
	{err: ErrRevisionConflict, code: "REVISION_CONFLICT"},
	{err: ErrParentDeleted, code: "PARENT_DELETED"},
	{err: ErrAgentOffline, code: "AGENT_OFFLINE"},
	{err: ErrCycle, code: "CYCLE"},
	{err: publication.ErrInvalidScope, code: "PUBLICATION_INVALID_SCOPE"},
	{err: publication.ErrInvalidViewer, code: "PUBLICATION_INVALID_VIEWER"},
	{err: publication.ErrInvalidRootVideoIDs, code: "PUBLICATION_INVALID_ROOT_VIDEO_IDS"},
	{err: publication.ErrNotFound, code: "PUBLICATION_NOT_FOUND"},
	{err: ErrYouTubeNotConnected, code: "YOUTUBE_NOT_CONNECTED"},
	{err: youtubeaccount.ErrClientMissing, code: "CLIENT_MISSING"},
	{err: youtubeaccount.ErrScopeMissing, code: "YOUTUBE_SCOPE_MISSING"},
	{err: youtubeaccount.ErrInvalidRefreshToken, code: "YOUTUBE_ACCOUNT_INVALID_REFRESH_TOKEN"},
	{err: youtubeaccount.ErrInvalidChannelID, code: "YOUTUBE_ACCOUNT_INVALID_CHANNEL_ID"},
	{err: youtubeaccount.ErrInvalidChannelTitle, code: "YOUTUBE_ACCOUNT_INVALID_CHANNEL_TITLE"},
	{err: youtubeaccount.ErrNotFound, code: "YOUTUBE_ACCOUNT_NOT_FOUND"},
	{err: ErrYouTubeCanceled, code: "YOUTUBE_CANCELED"},
	{err: ErrYouTubeDenied, code: "YOUTUBE_DENIED"},
	{err: ErrYouTubeNoChannel, code: "YOUTUBE_NO_CHANNEL"},
	{err: ErrRelayOffline, code: "RELAY_OFFLINE"},
	{err: ErrDeviceLimit, code: "DEVICE_LIMIT"},
	{err: ErrRelayNoAnswer, code: "RESULT_UNKNOWN"},
	{err: ErrRelayInvalidInput, code: "INVALID_INPUT"},
	{err: device.ErrInvalidDeviceID, code: "DEVICE_INVALID_DEVICE_ID"},
	{err: device.ErrInvalidName, code: "DEVICE_INVALID_NAME"},
	{err: device.ErrNotFound, code: "DEVICE_NOT_FOUND"},
}

// DescribeError は、エラーを境界のコードに変える。表にないエラーは fallback にし、known に false を返す。
func DescribeError(err error, fallback string) (ErrorInfo, bool) {
	if conflict, ok := errors.AsType[*StateConflictError](err); ok {
		if conflict.CurrentState == "" {
			return ErrorInfo{Code: "STATE_CONFLICT"}, true
		}

		state := conflict.CurrentState

		return ErrorInfo{Code: "STATE_CONFLICT", CurrentState: &state}, true
	}

	if folder, ok := errors.AsType[*FolderError](err); ok {
		return ErrorInfo{Code: "FOLDER_FAILED", Reason: folder.Reason}, true
	}

	if youtube, ok := errors.AsType[*YouTubeError](err); ok {
		return ErrorInfo{Code: "YOUTUBE_FAILED", Reason: youtube.Reason}, true
	}

	if _, ok := errors.AsType[*VoiceAddError](err); ok {
		return ErrorInfo{Code: "VOICE_ADD_FAILED"}, true
	}

	var names, projectNames []string
	if placeholder, ok := errors.AsType[*template.PlaceholderError](err); ok {
		names = placeholder.Names
	}

	if isDefault, ok := errors.AsType[*template.DefaultError](err); ok {
		projectNames = isDefault.ProjectNames
	}

	var seconds *float64
	if secondsErr, ok := errors.AsType[*voice.SecondsError](err); ok {
		seconds = &secondsErr.Seconds
	}

	for _, m := range errorCodes {
		if errors.Is(err, m.err) {
			return ErrorInfo{Code: m.code, Names: names, ProjectNames: projectNames, Seconds: seconds}, true
		}
	}

	return ErrorInfo{Code: fallback}, false
}
