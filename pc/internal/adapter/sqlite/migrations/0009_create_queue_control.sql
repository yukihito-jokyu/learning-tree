-- 作成キューの運転の状態と実行枠（設計書 data.md の queue_control）。main の1行だけを持ち、消さない。
-- 実行枠の確保と解放は、依頼の状態の更新と同じトランザクションで行う。
CREATE TABLE queue_control (
    slot_id            TEXT    NOT NULL PRIMARY KEY DEFAULT 'main' CHECK (slot_id = 'main'),
    run_state          TEXT    NOT NULL DEFAULT 'active' CHECK (run_state IN ('active', 'stopping', 'stopped')),
    running_request_id TEXT    REFERENCES requests (id) ON DELETE SET NULL,
    updated_at         INTEGER NOT NULL
) STRICT;

INSERT INTO queue_control (slot_id, run_state, running_request_id, updated_at)
VALUES ('main', 'active', NULL, CAST(unixepoch('subsec') * 1000 AS INTEGER));
