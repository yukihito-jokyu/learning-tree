package prereq

import (
	"context"
	"testing"
)

func TestMissingVoiceIsReported(t *testing.T) {
	t.Setenv("LOCAL_TTS_HOME", t.TempDir())
	items := Check(context.Background(), "no-such-voice")
	last := items[len(items)-1]
	if last.OK || last.Hint == "" {
		t.Fatalf("無い声が OK になった: %+v", last)
	}
}
