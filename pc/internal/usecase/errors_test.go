package usecase

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/youtubeaccount"
)

func TestDescribeError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		err              error
		wantCode         string
		wantProjectNames []string
		wantReason       string
		wantKnown        bool
	}{
		{
			name:      "voice add の失敗は、local-tts の出力の末尾を付けずに VOICE_ADD_FAILED",
			err:       fmt.Errorf("add voice: %w", &VoiceAddError{Reason: "engine voxcpm2 is not installed"}),
			wantCode:  "VOICE_ADD_FAILED",
			wantKnown: true,
		},
		{
			name: "既定のテンプレートは、既定にしているプロジェクトの名前を付けて TEMPLATE_IS_DEFAULT",
			err: fmt.Errorf("delete: %w", &template.DefaultError{
				Err:          template.ErrTemplateIsDefault,
				ProjectNames: []string{"線形代数", "量子力学"},
			}),
			wantCode:         "TEMPLATE_IS_DEFAULT",
			wantProjectNames: []string{"線形代数", "量子力学"},
			wantKnown:        true,
		},
		{
			name:      "包んだ domain のエラーは表のコード",
			err:       fmt.Errorf("find template: %w", template.ErrNotFound),
			wantCode:  "TEMPLATE_NOT_FOUND",
			wantKnown: true,
		},
		{
			name:      "uv が無ければ、VOICEVOX を選んでいても TTS_NOT_READY",
			err:       fmt.Errorf("speak: %w", ErrUVMissing),
			wantCode:  "TTS_NOT_READY",
			wantKnown: true,
		},
		{
			name:      "VOICEVOX ENGINE が合成の途中で止まれば VOICEVOX_NOT_RUNNING",
			err:       fmt.Errorf("speak: %w: %w: %w", ErrVoicevoxNotRunning, errFake, errFake),
			wantCode:  "VOICEVOX_NOT_RUNNING",
			wantKnown: true,
		},
		{
			name:       "YouTube とのやりとりの失敗は、理由を付けて YOUTUBE_FAILED",
			err:        fmt.Errorf("authorize youtube: %w", &YouTubeError{Reason: "token exchange: status 400"}),
			wantCode:   "YOUTUBE_FAILED",
			wantReason: "token exchange: status 400",
			wantKnown:  true,
		},
		{
			name:      "OAuth クライアントが無ければ、設計書のまま CLIENT_MISSING",
			err:       fmt.Errorf("find youtube client: %w", youtubeaccount.ErrClientMissing),
			wantCode:  "CLIENT_MISSING",
			wantKnown: true,
		},
		{
			name:      "学習者がやめたら YOUTUBE_CANCELED",
			err:       fmt.Errorf("authorize youtube: %w", ErrYouTubeCanceled),
			wantCode:  "YOUTUBE_CANCELED",
			wantKnown: true,
		},
		{
			name:      "YouTube のアカウントの更新用の鍵の誤りは YOUTUBE_ACCOUNT_INVALID_REFRESH_TOKEN",
			err:       fmt.Errorf("new youtube account: %w", youtubeaccount.ErrInvalidRefreshToken),
			wantCode:  "YOUTUBE_ACCOUNT_INVALID_REFRESH_TOKEN",
			wantKnown: true,
		},
		{
			name:      "YouTube のアカウントのチャンネルの IDの誤りは YOUTUBE_ACCOUNT_INVALID_CHANNEL_ID",
			err:       fmt.Errorf("new youtube account: %w", youtubeaccount.ErrInvalidChannelID),
			wantCode:  "YOUTUBE_ACCOUNT_INVALID_CHANNEL_ID",
			wantKnown: true,
		},
		{
			name:      "YouTube のアカウントのチャンネルの名前の誤りは YOUTUBE_ACCOUNT_INVALID_CHANNEL_TITLE",
			err:       fmt.Errorf("new youtube account: %w", youtubeaccount.ErrInvalidChannelTitle),
			wantCode:  "YOUTUBE_ACCOUNT_INVALID_CHANNEL_TITLE",
			wantKnown: true,
		},
		{
			name:      "YouTube のアカウントの鍵が無いことの誤りは YOUTUBE_ACCOUNT_NOT_FOUND",
			err:       fmt.Errorf("new youtube account: %w", youtubeaccount.ErrNotFound),
			wantCode:  "YOUTUBE_ACCOUNT_NOT_FOUND",
			wantKnown: true,
		},
		{name: "表にないエラーは fallback", err: errFake, wantCode: "SAVE_FAILED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, known := DescribeError(tt.err, "SAVE_FAILED")
			if got.Code != tt.wantCode || known != tt.wantKnown || got.Reason != tt.wantReason ||
				!slices.Equal(got.ProjectNames, tt.wantProjectNames) {
				t.Errorf(
					"DescribeError() = %+v, %v, want code %s, projectNames %v, known %v",
					got, known, tt.wantCode, tt.wantProjectNames, tt.wantKnown,
				)
			}
		})
	}
}

func TestDescribeError_StateConflict(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		err       error
		wantState *string
	}{
		{
			name:      "今の状態があれば、その名前を返す",
			err:       &StateConflictError{CurrentState: "saved"},
			wantState: new("saved"),
		},
		{
			name:      "状態を持たない対象（空）なら、今の状態は nil にする",
			err:       fmt.Errorf("delete project: %w", &StateConflictError{}),
			wantState: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, known := DescribeError(tt.err, "SAVE_FAILED")
			if !known || got.Code != "STATE_CONFLICT" {
				t.Fatalf("DescribeError() = (%q, %v), want (STATE_CONFLICT, true)", got.Code, known)
			}

			switch {
			case tt.wantState == nil && got.CurrentState != nil:
				t.Errorf("CurrentState = %q, want nil", *got.CurrentState)
			case tt.wantState != nil && (got.CurrentState == nil || *got.CurrentState != *tt.wantState):
				t.Errorf("CurrentState = %v, want %q", got.CurrentState, *tt.wantState)
			}
		})
	}
}

func TestDescribeError_Recording(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		err         error
		wantCode    string
		wantSeconds *float64
	}{
		{
			name: "長さが範囲の外なら、測った長さを付けて VOICE_INVALID_RECORDING",
			err: fmt.Errorf(
				"check recording: %w",
				&voice.SecondsError{Err: voice.ErrInvalidRecording, Seconds: 3.2},
			),
			wantCode:    "VOICE_INVALID_RECORDING",
			wantSeconds: new(3.2),
		},
		{
			name:     "空の録音は長さを付けずに VOICE_INVALID_RECORDING",
			err:      voice.ErrInvalidRecording,
			wantCode: "VOICE_INVALID_RECORDING",
		},
		{name: "受けない拡張子は VOICE_INVALID_EXT", err: voice.ErrInvalidExt, wantCode: "VOICE_INVALID_EXT"},
		{
			name:     "FFmpeg が無ければ FFMPEG_NOT_READY",
			err:      fmt.Errorf("measure: %w", ErrFFmpegMissing),
			wantCode: "FFMPEG_NOT_READY",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, known := DescribeError(tt.err, "INTERNAL")
			if got.Code != tt.wantCode || !known || !reflect.DeepEqual(got.Seconds, tt.wantSeconds) {
				t.Errorf("DescribeError() = %+v, %v, want code %s, seconds %v", got, known, tt.wantCode, tt.wantSeconds)
			}
		})
	}
}
