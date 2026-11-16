package store

import (
	"context"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestMigrateIsIdempotent(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "a.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v1, err := Migrate(ctx, db)
	if err != nil || v1 < 1 {
		t.Fatalf("v=%d err=%v", v1, err)
	}
	v2, err := Migrate(ctx, db)
	if err != nil || v2 != v1 {
		t.Fatalf("2 回目で版が変わった: %d -> %d (%v)", v1, v2, err)
	}
	var mode string
	db.QueryRow("PRAGMA journal_mode").Scan(&mode)
	if mode != "wal" {
		t.Fatalf("journal_mode=%s", mode)
	}
}

func TestRunSlotOnlyOneWinner(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := TryAcquireRunSlot(ctx, db, "req-"+string(rune('a'+i)))
			if err != nil {
				t.Error(err)
			}
			if ok {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("実行枠を取れたのが %d 本", wins.Load())
	}
}

// 版 1 の記録（基盤の検証で作った tts.* の声の設定）が、版 2 で default_voice と voicevox_url になる。
func TestMigrateV1VoiceSettings(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v1, _ := migrations.ReadFile("migrations/0001_init.sql")
	for _, q := range []string{string(v1), "PRAGMA user_version = 1",
		`INSERT INTO app_settings(key, value) VALUES ('tts.engine','voicevox'),('tts.voice',''),('tts.speaker','8'),('tts.voicevox_url','http://127.0.0.1:50021'),('theme','dark')`} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if v, err := Migrate(ctx, db); err != nil || v < 2 {
		t.Fatalf("v=%d err=%v", v, err)
	}
	got := map[string]string{}
	rows, _ := db.QueryContext(ctx, "SELECT key, value FROM app_settings")
	for rows.Next() {
		var k, v string
		_ = rows.Scan(&k, &v)
		got[k] = v
	}
	_ = rows.Close()
	want := map[string]string{"default_voice": "voicevox:8", "voicevox_url": "http://127.0.0.1:50021", "theme": "dark"}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s=%q（%v）", k, got[k], got)
		}
	}
	var slot, state string
	if err := db.QueryRowContext(ctx, "SELECT slot_id, run_state FROM queue_control").Scan(&slot, &state); err != nil || slot != "main" || state != "active" {
		t.Fatalf("実行枠: %s %s %v", slot, state, err)
	}
}
