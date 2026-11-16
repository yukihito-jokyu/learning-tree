-- 基盤の検証の最初の版：設定（T014）と実行枠（T006）だけ。ほかの表は機能の実装で版を足す。
CREATE TABLE app_settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
CREATE TABLE queue_control (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  state TEXT NOT NULL DEFAULT 'active' CHECK (state IN ('active', 'stopping', 'stopped')),
  running_request_id TEXT
);
INSERT INTO queue_control (id) VALUES (1);
