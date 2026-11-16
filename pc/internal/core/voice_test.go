package core

import (
	"testing"

	"learningtree/pc/internal/tts"
)

func TestVoiceRefRoundTrip(t *testing.T) {
	for _, s := range []tts.Selection{{Engine: "voxcpm2", Voice: "my-ui"}, {Engine: "omnivoice"}, {Engine: "voicevox", Speaker: 8}} {
		got, err := ParseVoiceRef(VoiceRef(s))
		if err != nil || got != s {
			t.Fatalf("%+v → %q → %+v %v", s, VoiceRef(s), got, err)
		}
	}
	for _, bad := range []string{"", "voxcpm2", "voicevox:x", "voicevox:-1", "other:a", "voxcpm2:../a"} {
		if _, err := ParseVoiceRef(bad); err == nil {
			t.Fatalf("%q を受けた", bad)
		}
	}
}

func TestLocalVoicevoxURL(t *testing.T) {
	for _, ok := range []string{"http://127.0.0.1:50021", "http://localhost:50021/"} {
		if err := LocalVoicevoxURL(ok); err != nil {
			t.Fatalf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"http://127.0.0.1:1@evil.example/", "https://127.0.0.1:50021", "http://127.0.0.1", "http://evil.example:50021", "http://127.0.0.1:50021/x"} {
		if err := LocalVoicevoxURL(bad); err == nil {
			t.Fatalf("%s を受けた", bad)
		}
	}
}
