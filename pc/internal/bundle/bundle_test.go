package bundle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractIsStable(t *testing.T) {
	dir := t.TempDir()
	a, err := ExtractMotionDeck(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(a, "scripts", "motion.mjs")); err != nil {
		t.Fatalf("motion.mjs が無い: %v", err)
	}
	b, err := ExtractMotionDeck(dir)
	if err != nil || a != b {
		t.Fatalf("2 回目で場所が変わった: %s %s %v", a, b, err)
	}
}

func TestExtractLocalTTS(t *testing.T) {
	dir := t.TempDir()
	a, err := ExtractLocalTTS(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"SKILL.md", "tools/pyproject.toml", "tools/uv.lock", "tools/src/local_tts/cli.py"} {
		if _, err := os.Stat(filepath.Join(a, f)); err != nil {
			t.Fatalf("%s が無い: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(a, "tools", ".venv")); err == nil {
		t.Fatal(".venv まで同梱している")
	}
}
