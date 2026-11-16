-- 版 2：実行枠の表を T006 の形（slot_id・run_state・updated_at）にし、声の設定を T014 の
-- default_voice（声の参照「エンジン:名前か話者の ID」）と voicevox_url にまとめる（声 D005）。
-- 外部キー（running_request_id → requests.id）は requests の表を作る版で足す。
CREATE TABLE queue_control_v2 (
  slot_id TEXT PRIMARY KEY NOT NULL DEFAULT 'main' CHECK (slot_id = 'main'),
  run_state TEXT NOT NULL DEFAULT 'active' CHECK (run_state IN ('active', 'stopping', 'stopped')),
  running_request_id TEXT,
  updated_at INTEGER NOT NULL
);
INSERT INTO queue_control_v2 (slot_id, run_state, running_request_id, updated_at)
  SELECT 'main', state, running_request_id, CAST(unixepoch('subsec') * 1000 AS INTEGER) FROM queue_control;
DROP TABLE queue_control;
ALTER TABLE queue_control_v2 RENAME TO queue_control;

INSERT INTO app_settings (key, value)
  SELECT 'default_voice', e.value || ':' || CASE
      WHEN e.value = 'voicevox' THEN COALESCE((SELECT value FROM app_settings WHERE key = 'tts.speaker'), '3')
      ELSE COALESCE((SELECT value FROM app_settings WHERE key = 'tts.voice'), '')
    END
  FROM app_settings e WHERE e.key = 'tts.engine'
  ON CONFLICT (key) DO UPDATE SET value = excluded.value;
INSERT INTO app_settings (key, value)
  SELECT 'voicevox_url', value FROM app_settings WHERE key = 'tts.voicevox_url'
  ON CONFLICT (key) DO UPDATE SET value = excluded.value;
DELETE FROM app_settings WHERE key LIKE 'tts.%';
