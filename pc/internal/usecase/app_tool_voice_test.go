package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

func TestAppToolUsecase_Call_voiceList(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.November, 15, 9, 0, 0, 0, time.UTC)
	ready := &LocalTTSStatus{
		Engines: []TTSEngine{
			{Engine: "voxcpm2", Installed: true, Model: true},
			{Engine: "omnivoice", Installed: true, Model: false},
			{Engine: "s2", Installed: true, Model: true},
		},
		Voices: []TTSVoice{{
			Name: "learner", Seconds: 10.08, CreatedAt: created,
			Transcript: strings.Repeat("あ", 41),
		}},
	}
	speakers := []VoicevoxSpeaker{{ID: 3, Name: "ずんだもん", Style: "ノーマル"}, {ID: 20, Name: "もち子さん", Style: "ノーマル"}}

	const (
		mac24Reason = `"recommended":{"engine":"voxcpm2","clone":true,` +
			`"reason":"Apple M4・メモリ 24GB。おすすめのエンジンは VoxCPM2 です。"}`
		voices = `"voices":[{"name":"learner","seconds":10.08,"createdAt":"2026-11-15T09:00:00Z",` +
			`"transcript":"ああああああああああああああああああああああああああああああああああああああああ"}]`
		speakersJSON = `"voicevoxSpeakers":[{"id":3,"name":"ずんだもん","style":"ノーマル","credit":"VOICEVOX:ずんだもん"},` +
			`{"id":20,"name":"もち子さん","style":"ノーマル","credit":"VOICEVOX:もち子(cv 明日葉よもぎ)"}]`
	)

	tests := []struct {
		name        string
		voice       string
		settings    map[string]string
		status      *LocalTTSStatus
		ttsErr      error
		speakers    []VoicevoxSpeaker
		voicevoxErr error
		spec        *MachineSpec
		specErr     error
		projectErr  error
		wantText    string
		wantAsked   []string
		wantLog     string
		wantErr     error
	}{
		{
			name:  "依頼のプロジェクトの声と、勧めるエンジン・準備・登録した声・話者を返す",
			voice: "voxcpm2:learner", status: ready, speakers: speakers, spec: mac24,
			wantText: `{"current":"voxcpm2:learner",` + mac24Reason + `,"engines":[` +
				`{"name":"voxcpm2","ready":true,"clone":true},{"name":"omnivoice","ready":false,"clone":true},` +
				`{"name":"voicevox","ready":true,"clone":false}],` + voices + `,` + speakersJSON + `}`,
			wantAsked: []string{"http://127.0.0.1:50021"}, wantLog: "info app_tool voice_list: ok",
		},
		{
			name:  "VOICEVOX ENGINE が答えなければ話者を省き、notes に書く",
			voice: "voicevox:3", settings: map[string]string{"voicevox_url": "http://127.0.0.1:50121"},
			status: &LocalTTSStatus{}, voicevoxErr: errFake, spec: mac8,
			wantText: `{"current":"voicevox:3","recommended":{"engine":"voicevox","clone":false,` +
				`"reason":"メモリが 8GB で、声を作るエンジンには足りません。VOICEVOX のキャラクターの声を使います。"},"engines":[` +
				`{"name":"voxcpm2","ready":false,"clone":true},{"name":"omnivoice","ready":false,"clone":true},` +
				`{"name":"voicevox","ready":false,"clone":false}],"voices":[],` +
				`"notes":["VOICEVOX ENGINE（http://127.0.0.1:50121）が答えないため、話者を省いた。"]}`,
			wantAsked: []string{"http://127.0.0.1:50121"}, wantLog: "info app_tool voice_list: ok",
		},
		{
			name:  "性能を読めなければ、声を作れない PC として勧める",
			voice: "voicevox:3", status: &LocalTTSStatus{}, speakers: []VoicevoxSpeaker{}, specErr: errFake,
			wantText: `{"current":"voicevox:3","recommended":{"engine":"voicevox","clone":false,` +
				`"reason":"PC の性能を読めなかったため、声を作れない PC として扱います。VOICEVOX のキャラクターの声を使います。"},"engines":[` +
				`{"name":"voxcpm2","ready":false,"clone":true},{"name":"omnivoice","ready":false,"clone":true},` +
				`{"name":"voicevox","ready":true,"clone":false}],"voices":[],"voicevoxSpeakers":[]}`,
			wantAsked: []string{"http://127.0.0.1:50021"}, wantLog: "info app_tool voice_list: ok",
		},
		{
			name:  "local-tts の doctor が失敗したら TTS_NOT_READY にする",
			voice: "voxcpm2:learner", ttsErr: ErrUVMissing, spec: mac24,
			wantLog: "warn app_tool voice_list: TTS_NOT_READY: ", wantErr: ErrAppToolTTSNotReady,
		},
		{
			name:  "プロジェクトを読めなければ包んで返す",
			voice: "voxcpm2:learner", status: ready, projectErr: errFake,
			wantLog: "warn app_tool voice_list: STEP_FAILED: find project: ", wantErr: errFake,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			vv := &fakeVoicevoxClient{speakers: tt.speakers, err: tt.voicevoxErr}
			uc, logs, id := newVoiceListUsecase(
				tt.voice, tt.projectErr, &fakeAppSettingRepository{settings: tt.settings}, AppToolClients{
					TTS:      &fakeLocalTTSClient{status: tt.status, err: tt.ttsErr},
					Voicevox: vv,
					Machine:  &fakeMachineClient{spec: tt.spec, err: tt.specErr},
				},
			)

			got, err := uc.Call(t.Context(), CallAppToolInput{Key: "k", RequestID: id.String(), Tool: "voice_list"})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Call() error = %v, want %v", err, tt.wantErr)
			}

			// 失敗は誤りのコードを、成功は ok だけを依頼のログに残す（長い一覧と録音の文字起こしは残さない）
			if l := logs.of(id); len(l) != 1 || !strings.HasPrefix(l[0], tt.wantLog) {
				t.Errorf("logs = %q, want 1 line starting with %q", l, tt.wantLog)
			}

			if tt.wantErr != nil {
				return
			}

			checkVoiceList(t, got, tt.wantText, vv.asked, tt.wantAsked)
		})
	}
}

func TestAppToolUsecase_Call_voicePlan(t *testing.T) {
	t.Parallel()

	const plan = `{"profile":"local-tts-ssml-1.1-subset","warnings":[],"events":[{"type":"break","ms":500}]}`

	tests := []struct {
		name        string
		ssml        *string
		plan        string
		planErr     error
		wantText    string
		wantPlanned []string
		wantCode    string
		wantMessage string // 空でなければ、*StepError の Output に含む文
		wantLog     string
	}{
		{
			name: "SSML を local-tts の plan に渡し、区切りの JSON をそのまま返して、ログにも残す",
			ssml: new(`<speak><break time="500ms"/></speak>`), plan: plan,
			wantText: plan, wantPlanned: []string{`<speak><break time="500ms"/></speak>`},
			wantLog: "info app_tool voice_plan: ok: " + plan,
		},
		{
			name: "SSML が空なら plan を呼ばずに INVALID_ARGUMENT にする", ssml: new(""),
			wantCode: AppToolCodeInvalidArgument, wantLog: "warn app_tool voice_plan: INVALID_ARGUMENT: ",
		},
		{
			name:     "SSML が無ければ INVALID_ARGUMENT にする",
			wantCode: AppToolCodeInvalidArgument, wantLog: "warn app_tool voice_plan: INVALID_ARGUMENT: ",
		},
		{
			name: "plan が失敗したら、命令の出力の末尾を持つ STEP_FAILED にする", ssml: new("<speak><audio/></speak>"),
			planErr:     &StepError{Output: "local-tts plan: exit status 2: ERROR: unsupported"},
			wantPlanned: []string{"<speak><audio/></speak>"},
			wantCode:    AppToolCodeStepFailed, wantMessage: "ERROR: unsupported",
			wantLog: "warn app_tool voice_plan: STEP_FAILED: ",
		},
		{
			name: "local-tts を使えなくても、設計書どおり STEP_FAILED にする", ssml: new("<speak>a</speak>"),
			planErr: ErrUVMissing, wantPlanned: []string{"<speak>a</speak>"},
			wantCode: AppToolCodeStepFailed, wantLog: "warn app_tool voice_plan: STEP_FAILED: ",
		},
		{
			name: "答えが64KiBを超えたら、SSML を分けて呼ぶよう書いた STEP_FAILED にする", ssml: new("<speak>a</speak>"),
			plan: strings.Repeat("a", maxAppToolText+1), wantPlanned: []string{"<speak>a</speak>"},
			wantCode: AppToolCodeStepFailed, wantMessage: "SSML を分けて呼ぶ",
			wantLog: "warn app_tool voice_plan: STEP_FAILED: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tts := &fakeLocalTTSClient{plan: tt.plan, planErr: tt.planErr}
			uc, logs, id := newVoiceListUsecase(
				"voxcpm2:learner",
				nil,
				&fakeAppSettingRepository{},
				AppToolClients{TTS: tts},
			)

			got, err := uc.Call(
				t.Context(),
				CallAppToolInput{Key: "k", RequestID: id.String(), Tool: "voice_plan", SSML: tt.ssml},
			)

			checkVoicePlanCall(t, tts.planned, logs.of(id), tt.wantPlanned, tt.wantLog)

			if tt.wantCode != "" {
				checkVoicePlanError(t, err, tt.wantCode, tt.wantMessage)

				return
			}

			if err != nil {
				t.Fatalf("Call() error = %v", err)
			}

			if fmt.Sprint(got.Content) != fmt.Sprint([]AppToolContent{{Text: tt.wantText}}) {
				t.Errorf("Call() = %v, want %s", got.Content, tt.wantText)
			}
		})
	}
}

func TestFitVoiceList(t *testing.T) {
	t.Parallel()

	speaker := voiceListSpeaker{ID: 1, Name: strings.Repeat("話", 100), Style: "ノーマル"}
	registered := voiceListVoice{Name: "v", Transcript: strings.Repeat("声", 40)}

	tests := []struct {
		name         string
		speakers     int
		voices       int
		wantSpeakers int
		wantVoices   int
		wantNote     string
	}{
		{name: "64KiB に収まれば、そのまま返す", speakers: 100, voices: 10, wantSpeakers: 100, wantVoices: 10},
		{
			name: "64KiB を超えれば、話者を後ろから省いて notes に書く", speakers: 1000, voices: 10,
			wantSpeakers: 179, wantVoices: 10,
			wantNote: "64KiB に収めるため、話者は先頭の 179 件、声は先頭の 10 件だけを返した。",
		},
		{
			name: "話者を省いても超えれば、声も後ろから省く", speakers: 0, voices: 1000,
			wantSpeakers: 0, wantVoices: 405,
			wantNote: "64KiB に収めるため、話者は先頭の 0 件、声は先頭の 405 件だけを返した。",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			list := slices.Repeat([]voiceListSpeaker{speaker}, tt.speakers)

			got, err := fitVoiceList(voiceList{
				Voices: slices.Repeat([]voiceListVoice{registered}, tt.voices), VoicevoxSpeakers: &list,
			})
			if err != nil {
				t.Fatalf("fitVoiceList() error = %v", err)
			}

			if len(got) > maxAppToolText {
				t.Errorf("len = %d, want <= %d", len(got), maxAppToolText)
			}

			speakers, voices, note := countVoiceList(t, got)
			if speakers != tt.wantSpeakers || voices != tt.wantVoices || note != tt.wantNote {
				t.Errorf("fitVoiceList() = %d speakers %d voices %q, want %d %d %q",
					speakers, voices, note, tt.wantSpeakers, tt.wantVoices, tt.wantNote)
			}
		})
	}
}

// checkVoicePlanError は、誤りのコードと、message があれば StepError の Output に含むことを確かめる。
func checkVoicePlanError(t *testing.T, err error, code, message string) {
	t.Helper()

	if err == nil || AppToolErrorCode(err) != code {
		t.Fatalf("Call() error = %v (code %s), want code %s", err, AppToolErrorCode(err), code)
	}

	if message == "" {
		return
	}

	if step, ok := errors.AsType[*StepError](err); !ok || !strings.Contains(step.Output, message) {
		t.Errorf("Call() error = %v, want StepError containing %q", err, message)
	}
}

// checkVoicePlanCall は、plan に渡した SSML と、依頼のログが1行で want で始まることを確かめる。
func checkVoicePlanCall(t *testing.T, planned, logs, wantPlanned []string, wantLog string) {
	t.Helper()

	if !slices.Equal(planned, wantPlanned) {
		t.Errorf("planned = %q, want %q", planned, wantPlanned)
	}

	if len(logs) != 1 || !strings.HasPrefix(logs[0], wantLog) {
		t.Errorf("logs = %q, want 1 line starting with %q", logs, wantLog)
	}
}

// checkVoiceList は、voice_list の答えの文と、話者を聞いた VOICEVOX ENGINE の場所を確かめる。
func checkVoiceList(t *testing.T, got *AppToolOutput, wantText string, asked, wantAsked []string) {
	t.Helper()

	if fmt.Sprint(got.Content) != fmt.Sprint([]AppToolContent{{Text: wantText}}) {
		t.Errorf("Call() = %v,\nwant %s", got, wantText)
	}

	if !slices.Equal(asked, wantAsked) {
		t.Errorf("asked = %q, want %q", asked, wantAsked)
	}
}

// countVoiceList は、答えの JSON の話者と声の数と、初めの notes を返す。
func countVoiceList(t *testing.T, text string) (int, int, string) {
	t.Helper()

	var l voiceList
	if err := json.Unmarshal([]byte(text), &l); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	speakers, note := 0, ""
	if l.VoicevoxSpeakers != nil {
		speakers = len(*l.VoicevoxSpeakers)
	}

	if len(l.Notes) > 0 {
		note = l.Notes[0]
	}

	return speakers, len(l.Voices), note
}

// newVoiceListUsecase は、声の参照 ref のプロジェクトの作成中の依頼と、鍵 k のセッションで AppToolUsecase を作る。
func newVoiceListUsecase(
	ref string,
	projectErr error,
	settings *fakeAppSettingRepository,
	clients AppToolClients,
) (*AppToolUsecase, *fakeRequestLogRepository, request.ID) {
	p := project.Reconstruct(project.Record{ID: project.NewID(), Name: "p", Voice: ref})
	id := request.NewID()
	logs := &fakeRequestLogRepository{}
	uc := NewAppToolUsecase(
		fakeAppToolSessionReader{session: AppToolSession{RequestID: id, Key: "k", Folder: "/work/v1"}},
		AppToolRecords{
			Requests: &fakeRequestQueueRepository{requests: []*request.Request{
				request.Reconstruct(request.Record{ID: id, ProjectID: p.ID(), State: request.StateRunning}),
			}},
			Projects: &fakeProjectRepository{projects: []*project.Project{p}, err: projectErr},
			Settings: settings,
			Logs:     logs,
		},
		clients,
	)
	uc.now = func() time.Time { return time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC) }

	return uc, logs, id
}
