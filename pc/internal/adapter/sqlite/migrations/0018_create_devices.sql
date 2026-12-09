-- つないだスマホ（設計書 data.md の devices）。id は取り次ぎ役が付ける。スマホの鍵は取り次ぎ役だけが持ち、PC には置かない。
-- 外した行は残し、一覧には出さない。
CREATE TABLE devices (
    id           TEXT    NOT NULL PRIMARY KEY CHECK (length(id) = 36),
    name         TEXT    NOT NULL CHECK (length(name) BETWEEN 1 AND 40),
    state        TEXT    NOT NULL DEFAULT 'paired' CHECK (state IN ('paired', 'revoked')),
    relay_synced INTEGER NOT NULL DEFAULT 1 CHECK (relay_synced IN (0, 1)),
    paired_at    INTEGER NOT NULL,
    revoked_at   INTEGER,
    last_seen_at INTEGER
) STRICT;
