package acp

import (
	"context"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

// TestServeTools_voiceSpeak は、道具のサーバーから中核の受け口・AppToolUsecase・domain の検査までを通して、voice_speak が
// 依頼のプロジェクトの声で出力先の中に WAV を作らせ、答えの JSON を返すことと、検査の誤りのコードを確かめる。
func TestServeTools_voiceSpeak(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		arguments string
		want      string // 答えに含む文
		wantPath  string // 空でなければ、SpeakFile に渡した場所
	}{
		{
			name:      "文と場所を中核に渡し、依頼の声で出力先の中に WAV を作らせて JSON を返す",
			arguments: `{"text":"Q&A <入門>","out":"voice/try.wav"}`,
			want: `"text":"{\"out\":\"voice/try.wav\",\"seconds\":2.5,` +
				`\"engine\":\"voxcpm2\",\"voice\":\"learner\"}"}],"isError":false`,
			wantPath: "/work/voice/try.wav",
		},
		{
			name:      "text が300文字を超えれば INVALID_ARGUMENT にする",
			arguments: `{"text":"` + strings.Repeat("あ", 301) + `","out":"a.wav"}`,
			want:      `"text":"INVALID_ARGUMENT: agentconnection: invalid text"}],"isError":true`,
		},
		{
			name:      "out が .wav で終わらなければ INVALID_ARGUMENT にする",
			arguments: `{"text":"あ","out":"a.txt"}`,
			want:      `"text":"INVALID_ARGUMENT: agentconnection: invalid out"}],"isError":true`,
		},
		{
			name:      "out が出力先の外を指せば OUTSIDE_FOLDER にする",
			arguments: `{"text":"あ","out":"../a.wav"}`,
			want: `"text":"OUTSIDE_FOLDER: resolve out: ../a.wav: usecase: outside output folder"}],` +
				`"isError":true`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tts := &speakTTS{}
			srv := httptest.NewServer(NewToolHandler(newSpeakUsecase(t, tts)))
			t.Cleanup(srv.Close)

			lines := serve(
				t,
				ToolServerConfig{URL: srv.URL, KeyFile: toolKeyFile(t, true), RequestID: sizeRequestID.String()},
				[]string{`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"voice_speak","arguments":` +
					tt.arguments + `}}`},
			)

			checkLines(t, lines, []string{tt.want})

			var want []string
			if tt.wantPath != "" {
				want = []string{tt.wantPath}
			}

			if !slices.Equal(tts.paths, want) {
				t.Errorf("SpeakFile に渡した場所 = %q, want %q", tts.paths, want)
			}
		})
	}
}

// newSpeakUsecase は、作成中の依頼1つ・鍵 key-1・出力先 /work のセッションと、声が voxcpm2:learner のプロジェクトで、
// 本物の AppToolUsecase を作る。
func newSpeakUsecase(t *testing.T, tts usecase.LocalTTSClient) *usecase.AppToolUsecase {
	t.Helper()

	end := make(chan struct{})

	t.Cleanup(func() { close(end) })

	return usecase.NewAppToolUsecase(
		speakSession{done: end},
		usecase.AppToolRecords{
			Requests: sizeRequests{},
			Logs:     sizeLogs{},
			Projects: speakProjects{},
			Settings: speakSettings{},
		},
		usecase.AppToolClients{TTS: tts, Folders: speakFolders{}},
	)
}

type speakSession struct{ done chan struct{} }

func (s speakSession) AppToolSession() usecase.AppToolSession {
	return usecase.AppToolSession{RequestID: sizeRequestID, Key: "key-1", Folder: "/work", Done: s.done}
}

// speakProjects は、どの ID にも声が voxcpm2:learner のプロジェクトを返す。
type speakProjects struct{ usecase.ProjectRepository }

func (speakProjects) FindByID(_ context.Context, id project.ID) (*project.Project, error) {
	return project.Reconstruct(project.Record{ID: id, Name: "p", Voice: "voxcpm2:learner"}), nil
}

// speakSettings は、設定を何も保存していない記録。
type speakSettings struct{ usecase.AppSettingRepository }

func (speakSettings) List(context.Context) ([]*appsetting.AppSetting, error) { return nil, nil }

// speakFolders は、.. を含む相対パスを出力先の外とし、ほかはつないだパスを返す。
type speakFolders struct{ usecase.FolderClient }

func (speakFolders) ResolveInside(_ context.Context, folder, rel string) (string, error) {
	if strings.Contains(rel, "..") {
		return "", fmt.Errorf("%s: %w", rel, usecase.ErrOutsideFolder)
	}

	return filepath.Join(folder, rel), nil
}

// speakTTS は、SpeakFile に渡した場所を残し、2.5秒の WAV を作ったことにする local-tts。
type speakTTS struct {
	sizeTTS

	paths []string
}

func (s *speakTTS) SpeakFile(_ context.Context, _ usecase.TTSSpeech, path string) (float64, error) {
	s.paths = append(s.paths, path)

	return 2.5, nil
}
