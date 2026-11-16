package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuide(t *testing.T) {
	b := &Box{}
	r := b.Call(context.Background(), "r1", "guide", json.RawMessage(`{"section":"style"}`))
	if r.IsError || !strings.Contains(r.Content[0]["text"].(string), "#") {
		t.Fatalf("%+v", r)
	}
	if r := b.Call(context.Background(), "r1", "guide", json.RawMessage(`{"section":"x"}`)); !r.IsError {
		t.Fatal("知らない節が通った")
	}
	if r := b.Call(context.Background(), "r1", "rm", nil); !r.IsError {
		t.Fatal("知らない道具が通った")
	}
}

func TestVoiceToolsNeedRunningRequest(t *testing.T) {
	b := &Box{Lookup: func(string) (Request, bool) { return Request{}, false }}
	r := b.Call(context.Background(), "r1", "voice_list", nil)
	if !r.IsError || !strings.HasPrefix(r.Content[0]["text"].(string), "NOT_RUNNING") {
		t.Fatalf("%+v", r)
	}
}

func TestVoiceSpeakRejectsOutside(t *testing.T) {
	dir := t.TempDir()
	b := &Box{Lookup: func(string) (Request, bool) { return Request{Folder: dir}, true }}
	for _, out := range []string{"../x.wav", "/tmp/x.wav", "a/../../x.wav"} {
		r := b.Call(context.Background(), "r1", "voice_speak", json.RawMessage(`{"text":"あ","out":"`+out+`"}`))
		if !r.IsError || !strings.HasPrefix(r.Content[0]["text"].(string), "OUTSIDE_FOLDER") {
			t.Fatalf("%s: %+v", out, r)
		}
	}
	if r := b.Call(context.Background(), "r1", "voice_speak", json.RawMessage(`{"text":"あ","out":"x.mp3"}`)); !r.IsError {
		t.Fatal(".wav でない出力が通った")
	}
	long := strings.Repeat("あ", MaxSpeakChars+1)
	if r := b.Call(context.Background(), "r1", "voice_speak", json.RawMessage(`{"text":"`+long+`","out":"x.wav"}`)); !r.IsError {
		t.Fatal("長すぎる文が通った")
	}
}

func TestInsideSymlink(t *testing.T) {
	dir, other := t.TempDir(), t.TempDir()
	if err := os.Symlink(other, filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	if _, err := Inside(dir, "link/x.wav"); err == nil {
		t.Fatal("外へのシンボリックリンクが通った")
	}
	if _, err := Inside(dir, "link/new/x.wav"); err == nil {
		t.Fatal("外へのシンボリックリンクの下に作ろうとした")
	}
	if _, err := os.Stat(filepath.Join(other, "new")); err == nil {
		t.Fatal("外にフォルダを作った")
	}
	p, err := Inside(dir, "voice/check.wav")
	if err != nil || !strings.HasSuffix(p, filepath.Join("voice", "check.wav")) {
		t.Fatalf("%s %v", p, err)
	}
}
