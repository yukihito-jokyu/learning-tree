-- 依頼ごとのログ（設計書 data.md の request_logs）。追記だけを行い、依頼とともに消える。
-- 主キーの先頭が request_id なので、依頼ごとの読み出しに索引を足さない。
CREATE TABLE request_logs (
    request_id TEXT    NOT NULL REFERENCES requests (id) ON DELETE CASCADE,
    seq        INTEGER NOT NULL CHECK (seq >= 1),
    at         INTEGER NOT NULL,
    level      TEXT    NOT NULL DEFAULT 'info' CHECK (level IN ('info', 'warn', 'error')),
    message    TEXT    NOT NULL,
    PRIMARY KEY (request_id, seq)
) STRICT;
