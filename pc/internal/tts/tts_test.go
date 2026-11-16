package tts

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"learningtree/pc/internal/bundle"
)

func TestRecommend(t *testing.T) {
	cases := []struct {
		s     Spec
		want  string
		clone bool
	}{
		{Spec{OS: "darwin", Arch: "arm64", MemoryGiB: 32}, "voxcpm2", true},
		{Spec{OS: "darwin", Arch: "arm64", MemoryGiB: 24}, "voxcpm2", true}, // 等号は上に入れる
		{Spec{OS: "darwin", Arch: "arm64", MemoryGiB: 16}, "omnivoice", true},
		{Spec{OS: "darwin", Arch: "arm64", MemoryGiB: 8}, "voicevox", false},
		{Spec{OS: "darwin", Arch: "amd64", MemoryGiB: 64}, "voicevox", false},
		{Spec{OS: "windows", Arch: "amd64", GPU: "RTX 3080", VRAMGiB: 10}, "voxcpm2", true},
		{Spec{OS: "windows", Arch: "amd64", GPU: "RTX 3060", VRAMGiB: 8}, "omnivoice", true},
		{Spec{OS: "windows", Arch: "amd64", GPU: "GTX 1650", VRAMGiB: 4}, "voicevox", false},
		{Spec{OS: "windows", Arch: "amd64"}, "voicevox", false},
	}
	for _, c := range cases {
		r := Recommend(c.s)
		if r.Engine != c.want || r.Clone != c.clone || r.Reason == "" {
			t.Errorf("%+v: %+v、望みは %s", c.s, r, c.want)
		}
	}
}

func TestSSMLEscapes(t *testing.T) {
	s := SSML(`a<b & c>d`)
	if !strings.Contains(s, "<s>a&lt;b &amp; c&gt;d</s>") {
		t.Fatal(s)
	}
}

func TestVoicesReadsHome(t *testing.T) {
	home := t.TempDir()
	vd := filepath.Join(home, "voices")
	_ = os.MkdirAll(vd, 0o750)
	_ = os.WriteFile(filepath.Join(vd, "a.json"), []byte(`{"transcript":"こんにちは","seconds":7.5,"created":"2026-11-15T10:00:00"}`), 0o600)
	_ = os.WriteFile(filepath.Join(vd, "a.wav"), []byte("x"), 0o600)
	_ = os.WriteFile(filepath.Join(vd, "orphan.json"), []byte(`{}`), 0o600) // 録音が無い
	vs, err := Voices(home)
	if err != nil || len(vs) != 1 || vs[0].Name != "a" || vs[0].Seconds != 7.5 {
		t.Fatalf("%+v %v", vs, err)
	}
}

// sine は 24kHz・モノラル・16 ビットの WAV を作る。
func sine(sec float64) []byte {
	n := int(24000 * sec)
	var pcm bytes.Buffer
	for i := range n {
		_ = binary.Write(&pcm, binary.LittleEndian, int16(8000*math.Sin(float64(i)*2*math.Pi*440/24000)))
	}
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+pcm.Len()))
	b.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(1), uint32(24000), uint32(48000), uint16(2), uint16(16)} {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(pcm.Len()))
	b.Write(pcm.Bytes())
	return b.Bytes()
}

func TestWavSeconds(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.wav")
	_ = os.WriteFile(p, sine(2.5), 0o600)
	if s, err := wavSeconds(p); err != nil || math.Abs(s-2.5) > 0.001 {
		t.Fatalf("%v %v", s, err)
	}
}

// fakeVoicevox は VOICEVOX ENGINE の読み上げの口（/version・/speakers・/audio_query・/synthesis）を真似る。
func fakeVoicevox(t *testing.T, speakers *[]int) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`"0.25.0"`)) })
	mux.HandleFunc("GET /speakers", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"name":"四国めたん","styles":[{"name":"ノーマル","id":2,"type":"talk"},{"name":"歌","id":3000,"type":"sing"}]},{"name":"ずんだもん","styles":[{"name":"ノーマル","id":3}]}]`))
	})
	mux.HandleFunc("POST /audio_query", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"speedScale": 1, "kana": r.URL.Query().Get("text")})
	})
	mux.HandleFunc("POST /synthesis", func(w http.ResponseWriter, r *http.Request) {
		var id int
		_ = json.Unmarshal([]byte(r.URL.Query().Get("speaker")), &id)
		*speakers = append(*speakers, id)
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write(sine(1.2))
	})
	return httptest.NewServer(mux)
}

func TestVoicevoxSpeakers(t *testing.T) {
	var got []int
	s := fakeVoicevox(t, &got)
	defer s.Close()
	v, sp, err := VoicevoxSpeakers(context.Background(), s.URL)
	if err != nil || v != "0.25.0" || len(sp) != 2 || sp[0].Credit != "VOICEVOX:四国めたん" || sp[1].ID != 3 {
		t.Fatalf("%s %+v %v", v, sp, err)
	}
	if _, _, err := VoicevoxSpeakers(context.Background(), "http://127.0.0.1:1"); err == nil {
		t.Fatal("動いていない VOICEVOX でエラーにならない")
	}
}

// live は同梱の local-tts を実際に uv で動かす。LT_TTS_LIVE=1 のときだけ（初回は uv が Python を入れる）。
func live(t *testing.T) Runner {
	t.Helper()
	if os.Getenv("LT_TTS_LIVE") == "" {
		t.Skip("LT_TTS_LIVE=1 で動かす")
	}
	rt := t.TempDir()
	dir, err := bundle.ExtractLocalTTS(rt)
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(rt, "work")
	_ = os.MkdirAll(work, 0o750)
	return Runner{Tools: filepath.Join(dir, "tools"), WorkDir: work}
}

func TestLiveDoctorAndPlan(t *testing.T) {
	r := live(t)
	d, err := r.Doctor(context.Background())
	if err != nil || d.Home.Path == "" || len(d.Engines) == 0 {
		t.Fatalf("%+v %v", d, err)
	}
	p, err := r.Plan(context.Background(), SSML("今日は、声の道具を確かめます。"))
	if err != nil || !bytes.Contains(p, []byte("声の道具")) {
		t.Fatalf("%s %v", p, err)
	}
}

// TestLiveVoicevoxThroughLocalTTS は、VOICEVOX の話者を一時の設定で渡して、local-tts の speak が
// その話者で /synthesis を呼ぶことを、偽の VOICEVOX ENGINE で確かめる。
func TestLiveVoicevoxThroughLocalTTS(t *testing.T) {
	r := live(t)
	var got []int
	s := fakeVoicevox(t, &got)
	defer s.Close()
	out := filepath.Join(t.TempDir(), "o.wav")
	res, err := r.Speak(context.Background(), SSML("こんにちは。"), Selection{Engine: "voicevox", Speaker: 2, VoicevoxURL: s.URL}, out)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || got[0] != 2 {
		t.Fatalf("話者 2 で呼ばれていない: %v", got)
	}
	if res.Seconds < 1 {
		t.Fatalf("長さ %v", res.Seconds)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatal(err)
	}
}

// TestLiveAddVoice は、画面の録音（webm の Opus）を WAV にし、声を登録して確認の文を作り、最後に消す。
// LT_TTS_LIVE=2 のときだけ（エンジンを動かすので数十秒かかる）。録音は LT_TTS_REC（本人の声）を使う。
func TestLiveAddVoice(t *testing.T) {
	if os.Getenv("LT_TTS_LIVE") != "2" || os.Getenv("LT_TTS_REC") == "" {
		t.Skip("LT_TTS_LIVE=2 と LT_TTS_REC=<本人の録音> で動かす")
	}
	r := live(t)
	ctx := context.Background()
	dir := t.TempDir()
	webm := filepath.Join(dir, "rec.webm")
	if _, err := run(exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-loglevel", "error", "-y", "-i", os.Getenv("LT_TTS_REC"), "-c:a", "libopus", webm)); err != nil {
		t.Fatal(err)
	}
	wav := filepath.Join(dir, "rec.wav")
	sec, err := PrepareRecording(ctx, webm, wav)
	if err != nil {
		t.Fatal(err)
	}
	const name = "lt-foundation-test"
	defer func() { _, _ = run(r.cmd(ctx, dir, "voice", "remove", name, "--yes")) }()
	res, err := r.AddVoice(ctx, name, wav, os.Getenv("LT_TTS_TEXT"), "voxcpm2", filepath.Join(dir, "sample.wav"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := wavSeconds(res.Sample)
	t.Logf("録音 %.2f 秒、確認の文 %.2f 秒（%v）\n%s", sec, s, err, res.Log)
	if err != nil || s < 1 {
		t.Fatal("確認の文の音声が無い")
	}
}
