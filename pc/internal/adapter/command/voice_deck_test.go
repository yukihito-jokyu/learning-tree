//go:build !windows

package command

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

func TestClient_SSMLDeck(t *testing.T) {
	t.Parallel()

	// node の台本は、motion-deck の ssml の代わりに、デッキの build/ssml にシーンごとの SSML を書く
	const wrote = "echo \"$@\" > \"$HOME/args\"\nmkdir -p \"$3/build/ssml\"\n" +
		"printf '<speak><mark name=\"c0\"/><s>終わり</s><mark name=\"c0e\"/></speak>' > \"$3/build/ssml/end.ssml\"\n" +
		"printf '<speak><s>A&amp;B</s></speak>\\n' > \"$3/build/ssml/intro.ssml\"\n" +
		"echo '2 シーンの SSML を書いた'\n"

	tests := []struct {
		name string
		node string
		// linkBuild なら、デッキの build をデッキの外のフォルダへのリンクにする
		linkBuild  bool
		want       []usecase.DeckSSML
		wantOutput string
		wantArgs   string
		wantErr    string
	}{
		{
			name: "前の SSML を消してから ssml を動かし、できた SSML をシーンの ID の順に全文のまま返す", node: wrote,
			want: []usecase.DeckSSML{
				{Scene: "end", SSML: `<speak><mark name="c0"/><s>終わり</s><mark name="c0e"/></speak>`},
				{Scene: "intro", SSML: "<speak><s>A&amp;B</s></speak>\n"},
			},
			wantOutput: "2 シーンの SSML を書いた\n",
			wantArgs:   "ssml <deck>",
		},
		{
			name: "文のあるシーンが無く SSML のフォルダができなければ空", node: "echo \"$@\" > \"$HOME/args\"\n",
			wantArgs: "ssml <deck>",
		},
		{
			name: "ssml が失敗したら、出力を付けて命令の失敗にする", node: "echo \"$@\" > \"$HOME/args\"\necho '英字が残る文' >&2\nexit 1\n",
			wantArgs: "ssml <deck>", wantErr: "英字が残る文",
		},
		{
			name: "ssml の後に SSML のフォルダを読めなければ、命令の出力を誤りと一緒に返す",
			node: "echo \"$@\" > \"$HOME/args\"\nmkdir -p \"$3/build\"\n" +
				"printf x > \"$3/build/ssml\"\necho 'SSML を書いた'\n",
			wantArgs:   "ssml <deck>",
			wantOutput: "SSML を書いた\n",
			wantErr:    "SSML のフォルダを読めない",
		},
		{
			name: "build がデッキの外へのリンクなら、外を消さずに命令の失敗にする", node: wrote, linkBuild: true,
			wantErr: "前の SSML を消せない",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, map[string]string{"node": tt.node})
			script := filepath.Join(f.dir, "motion-deck", "scripts", "motion.mjs")
			writeFile(t, script, "")

			deck, outside := prepareSSMLDeck(t, f.dir, tt.linkBuild)

			got, output, err := f.client().SSMLDeck(t.Context(), deck)
			checkStepErr(t, err, tt.wantErr)

			if output != tt.wantOutput {
				t.Errorf("ssml の出力 = %q, want %q", output, tt.wantOutput)
			}

			if _, statErr := os.Stat(filepath.Join(outside, "ssml", "keep.ssml")); statErr != nil {
				t.Errorf("デッキの外のファイルが消えた: %v", statErr)
			}

			if fmtSSML(got) != fmtSSML(tt.want) {
				t.Errorf("SSMLDeck() = %v, want %v", got, tt.want)
			}

			want := ""
			if tt.wantArgs != "" {
				want = script + " " + strings.ReplaceAll(tt.wantArgs, "<deck>", deck)
			}

			checkNodeArgs(t, f.dir, want)
		})
	}
}

func TestClient_NarrationHash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		files map[string]string // narration/scenes の中のファイル
		want  string
	}{
		{
			name: "WAV と印の .json があれば motion.hash を返す",
			files: map[string]string{
				"intro.wav": "RIFF", "intro.json": `{"marks":[],"motion":{"hash":"0123456789abcdef","tts":"local"}}`,
			},
			want: "0123456789abcdef",
		},
		{name: "WAV が無ければ空", files: map[string]string{"intro.json": `{"motion":{"hash":"0123456789abcdef"}}`}},
		{name: "印の .json が無ければ空", files: map[string]string{"intro.wav": "RIFF"}},
		{name: "motion の欄が無ければ空", files: map[string]string{"intro.wav": "RIFF", "intro.json": `{"marks":[]}`}},
		{name: "JSON として読めなければ空", files: map[string]string{"intro.wav": "RIFF", "intro.json": `{"motion":`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, nil)
			deck := filepath.Join(f.dir, "deck")
			mkdirDeck(t, deck)

			for name, body := range tt.files {
				writeFile(t, filepath.Join(deck, "narration", "scenes", name), body)
			}

			got, err := f.client().NarrationHash(t.Context(), deck, "intro")
			if err != nil || got != tt.want {
				t.Errorf("NarrationHash() = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestClient_NarrationVoices(t *testing.T) {
	t.Parallel()

	const twoScenes = `window.MOTION_TIMELINE = {"fps": 30, "scenes": [{"id": "intro"}, {"id": "body"}]};` + "\n"

	tests := []struct {
		name     string
		timeline string            // 空なら timeline.js を置かない
		files    map[string]string // narration/scenes の中のファイル
		want     []string
		wantErr  bool
	}{
		{
			name: "timeline.js のシーンの順に motion.voice を返す", timeline: twoScenes,
			files: map[string]string{
				"intro.wav": "RIFF", "intro.json": `{"motion":{"hash":"a","voice":"voicevox:3"}}`,
				"body.wav": "RIFF", "body.json": `{"motion":{"hash":"b","voice":"voicevox:8"}}`,
				"old.wav": "RIFF", "old.json": `{"motion":{"hash":"c","voice":"voicevox:1"}}`,
			},
			want: []string{"voicevox:3", "voicevox:8"},
		},
		{
			name: "WAV か印の .json が無いか、読めないシーンは空", timeline: twoScenes,
			files: map[string]string{
				"intro.json": `{"motion":{"voice":"voicevox:3"}}`, "body.wav": "RIFF", "body.json": `{`,
			},
			want: []string{"", ""},
		},
		{name: "timeline.js が無ければ失敗にする", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, nil)
			deck := filepath.Join(f.dir, "deck")
			mkdirDeck(t, deck)

			if tt.timeline != "" {
				writeFile(t, filepath.Join(deck, "timeline.js"), tt.timeline)
			}

			for name, body := range tt.files {
				writeFile(t, filepath.Join(deck, "narration", "scenes", name), body)
			}

			got, err := f.client().NarrationVoices(t.Context(), deck)
			if (err != nil) != tt.wantErr || !slices.Equal(got, tt.want) {
				t.Errorf("NarrationVoices() = %q, %v, want %q (err %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestClient_PlaceNarration(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, time.December, 7, 9, 30, 0, 0, time.UTC)

	tests := []struct {
		name string
		// exists なら前の声と印を置いておく。linkScenes なら narration/scenes をデッキの外へのリンクにする
		exists     bool
		linkScenes bool
		result     string
		wantJSON   map[string]any
		wantErr    bool
	}{
		{
			name: "WAV を置き、speak の JSON の欄をそのまま残して motion の欄を足した印を書く",
			result: `{"audio_seconds": 1.5, "sample_rate": 24000, ` +
				`"marks": [{"name": "c0", "frame": 0}], "text": "A<B&C"}`,
			wantJSON: map[string]any{
				"audio_seconds": 1.5, "sample_rate": float64(24000),
				"marks": []any{map[string]any{"name": "c0", "frame": float64(0)}}, "text": "A<B&C",
				"motion": map[string]any{
					"hash": "0123456789abcdef", "tts": "local", "voice": "voicevox:3", "engine": "voicevox",
					"created": "2026-12-07T09:30:00Z",
				},
			},
		},
		{
			name: "前の声と印があれば上書きする", exists: true, result: `{"audio_seconds": 1.5}`,
			wantJSON: map[string]any{
				"audio_seconds": 1.5,
				"motion": map[string]any{
					"hash": "0123456789abcdef", "tts": "local", "voice": "voicevox:3", "engine": "voicevox",
					"created": "2026-12-07T09:30:00Z",
				},
			},
		},
		{name: "speak の JSON が読めなければ、何も置かずに失敗にする", result: `{"audio_seconds":`, wantErr: true},
		{
			name: "置き場所がデッキの外へのリンクなら、外に書かずに失敗にする", linkScenes: true,
			result: `{"audio_seconds": 1.5}`, wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t, nil)
			deck := filepath.Join(f.dir, "deck")
			scenes := filepath.Join(deck, "narration", "scenes")
			outside := filepath.Join(f.dir, "outside")
			src := filepath.Join(f.dir, "tts", "output.wav")
			writeFile(t, src, "RIFF-scene")
			prepareScenes(t, scenes, outside, tt.exists, tt.linkScenes)

			err := f.client().PlaceNarration(t.Context(), deck, usecase.DeckNarration{
				Scene: "intro", WAV: src, Result: []byte(tt.result),
				Motion: usecase.NarrationMotion{
					Hash: "0123456789abcdef", TTS: "local", Voice: "voicevox:3", Engine: "voicevox", Created: created,
				},
			})
			if (err != nil) != tt.wantErr {
				t.Fatalf("PlaceNarration() error = %v, want error %v", err, tt.wantErr)
			}

			checkSceneFiles(t, outside, nil)

			switch {
			case tt.linkScenes:
			case tt.wantErr:
				checkSceneFiles(t, scenes, nil)
			default:
				checkSceneFiles(t, scenes, []string{"intro.json", "intro.wav"})
				checkPlacedNarration(t, scenes, tt.wantJSON)
			}
		})
	}
}

func TestClient_TimelineDeck(t *testing.T) {
	t.Parallel()

	f := newFixture(t, map[string]string{"node": "echo \"$@\" > \"$HOME/args\"\necho '仮の尺のシーン: 0'\n"})
	script := filepath.Join(f.dir, "motion-deck", "scripts", "motion.mjs")
	writeFile(t, script, "")

	deck := filepath.Join(f.dir, "deck")
	mkdirDeck(t, deck)

	got, err := f.client().TimelineDeck(t.Context(), deck)
	if err != nil || got != "仮の尺のシーン: 0\n" {
		t.Errorf("TimelineDeck() = %q, %v", got, err)
	}

	checkNodeArgs(t, f.dir, script+" timeline "+deck)
}

func TestLocalTTSClient_SpeakSSML(t *testing.T) {
	t.Parallel()

	const ssml = `<speak><mark name="c0"/><s>A&amp;B</s><mark name="c0e"/></speak>`

	tests := []struct {
		name      string
		uv        string // speakRecorder の後に続ける台本
		speech    usecase.TTSSpeech
		useErr    error
		wantMarks []string
		wantArgs  string // --output の後ろの引数
		wantStep  string
		wantErr   error
	}{
		{
			name: "SSML をそのまま speak にかけ、WAV と時刻の JSON と印の名前を渡す",
			uv: "printf 'RIFF-scene' > output.wav\n" +
				`printf '{"audio_seconds": 1.5, "marks": [{"name": "c0", "frame": 0}, ` +
				`{"name": "c0e", "frame": 36000}]}' > output.json` + "\n",
			speech:    usecase.TTSSpeech{Engine: "voxcpm2", Voice: "learner"},
			wantMarks: []string{"c0", "c0e"},
			wantArgs:  "output.wav --force --engine voxcpm2 --voice learner",
		},
		{
			name:     "VOICEVOX なら話者を設定で渡し、--voice を渡さない",
			uv:       "printf 'RIFF' > output.wav\nprintf '{\"marks\": []}' > output.json\n",
			speech:   usecase.TTSSpeech{Engine: "voicevox", Speaker: 3, VoicevoxURL: "http://127.0.0.1:50021"},
			wantArgs: "output.wav --force --engine voicevox", wantMarks: []string{},
		},
		{
			name: "use の誤りはそのまま返す", uv: "printf 'RIFF' > output.wav\nprintf '{}' > output.json\n",
			speech: usecase.TTSSpeech{Engine: "voxcpm2"}, useErr: errFakeUse, wantErr: errFakeUse,
			wantArgs: "output.wav --force --engine voxcpm2 --voice default", wantMarks: []string{},
		},
		{
			name:     "speak が失敗したら、出力の末尾を持つ StepError にする",
			uv:       "echo 'ERROR: engine down' >&2\nexit 1\n",
			speech:   usecase.TTSSpeech{Engine: "voxcpm2"},
			wantArgs: "output.wav --force --engine voxcpm2 --voice default",
			wantStep: "local-tts speak: exit status 1: ERROR: engine down",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := t.TempDir()
			c := newTTSFixture(t, ttsFixture{uv: speakRecorder(rec) + tt.uv})

			var got speakSSMLGot

			err := c.SpeakSSML(t.Context(), tt.speech, ssml, got.use(tt.useErr))

			checkNoSpeakDir(t, c)

			if !matchSpeakFileErr(err, tt.wantErr, tt.wantStep, "") {
				t.Fatalf("SpeakSSML() error = %v, want %v / StepError %q", err, tt.wantErr, tt.wantStep)
			}

			if got := readRecord(t, rec, "ssml"); got != ssml {
				t.Errorf("speak に渡した SSML = %q, want %q", got, ssml)
			}

			if args := strings.ReplaceAll(readRecord(t, rec, "args"), "\n", " "); !strings.HasSuffix(
				strings.TrimSpace(args), tt.wantArgs) {
				t.Errorf("uv の引数 = %q, want ... %q", args, tt.wantArgs)
			}

			if tt.wantStep == "" && (!slices.Equal(got.marks, tt.wantMarks) || got.wav == "") {
				t.Errorf("use に渡した印 = %q, WAV = %q, want %q と WAV", got.marks, got.wav, tt.wantMarks)
			}
		})
	}
}

// prepareSSMLDeck は、デッキと、デッキの外のフォルダ（中に残すべき SSML がある）を作り、両方を返す。
// linkBuild ならデッキの build を外へのリンクにし、そうでなければ build/ssml に前の SSML を置く。
func prepareSSMLDeck(t *testing.T, dir string, linkBuild bool) (string, string) {
	t.Helper()

	deck := filepath.Join(dir, "deck")
	outside := filepath.Join(dir, "outside")
	writeFile(t, filepath.Join(outside, "ssml", "keep.ssml"), "外")

	if !linkBuild {
		writeFile(t, filepath.Join(deck, "build", "ssml", "old.ssml"), "前の原稿")

		return deck, outside
	}

	mkdirDeck(t, deck)

	if err := os.Symlink(outside, filepath.Join(deck, "build")); err != nil {
		t.Fatal(err)
	}

	return deck, outside
}

// prepareScenes は、デッキの外のフォルダを作り、exists なら置き場所に前の声と印を置き、linkScenes なら置き場所を外への
// リンクにする。どちらでもなければ空のデッキを作る。
func prepareScenes(t *testing.T, scenes, outside string, exists, linkScenes bool) {
	t.Helper()

	mkdirDeck(t, outside)

	switch {
	case exists:
		writeFile(t, filepath.Join(scenes, "intro.wav"), "old")
		writeFile(t, filepath.Join(scenes, "intro.json"), `{"motion":{"hash":"old"}}`)

	case linkScenes:
		mkdirDeck(t, filepath.Dir(scenes))

		if err := os.Symlink(outside, scenes); err != nil {
			t.Fatal(err)
		}

	default:
		mkdirDeck(t, filepath.Dir(filepath.Dir(scenes)))
	}
}

var errFakeUse = errors.New("use failed")

// speakSSMLGot は、SpeakSSML が use に渡した印の名前と WAV の中身。
type speakSSMLGot struct {
	marks []string
	wav   string
}

// use は、渡されたものを残して err を返す use を返す。
func (g *speakSSMLGot) use(err error) func(usecase.TTSSpeechResult) error {
	return func(res usecase.TTSSpeechResult) error {
		g.marks = res.Marks
		if data, readErr := os.ReadFile(res.WAV); readErr == nil {
			g.wav = string(data)
		}

		return err
	}
}

// mkdirDeck は、フォルダを作る。
func mkdirDeck(t *testing.T, dir string) {
	t.Helper()

	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
}

// checkSceneFiles は、置き場所のファイルが want だけ（一時のファイルを残していない）ことを確かめる。
func checkSceneFiles(t *testing.T, scenes string, want []string) {
	t.Helper()

	entries, err := os.ReadDir(scenes)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}

	if !slices.Equal(names, want) {
		t.Errorf("置き場所のファイル = %q, want %q", names, want)
	}
}

// checkPlacedNarration は、置いた WAV の中身と、印の .json の欄と、< と & を書き換えていないことを確かめる。
func checkPlacedNarration(t *testing.T, scenes string, want map[string]any) {
	t.Helper()

	if wav, err := os.ReadFile(filepath.Join(scenes, "intro.wav")); err != nil || string(wav) != "RIFF-scene" {
		t.Errorf("置いた WAV = %q (%v), want RIFF-scene", wav, err)
	}

	data, err := os.ReadFile(filepath.Join(scenes, "intro.json"))
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err = json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}

	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	if string(gotJSON) != string(wantJSON) {
		t.Errorf("印の .json = %s, want %s", gotJSON, wantJSON)
	}

	if strings.Contains(string(data), `\u003c`) || strings.Contains(string(data), `\u0026`) {
		t.Errorf("印の .json が < か & を書き換えた: %s", data)
	}
}

func fmtSSML(s []usecase.DeckSSML) string {
	var b strings.Builder
	for _, d := range s {
		b.WriteString(d.Scene + "=" + d.SSML + ";")
	}

	return b.String()
}
