-- 取り次ぎ役へまだ送れていない知らせ（設計書 data.md の pending_notifications）。body_json は「知らせを送る（PCから取り次ぎ役へ）」の
-- 本文（type=notify の1通）。外したことの送り直しはこの表に置かず、devices.relay_synced だけで持つ。
CREATE TABLE pending_notifications (
    id         TEXT    NOT NULL PRIMARY KEY CHECK (length(id) = 36),
    kind       TEXT    NOT NULL CHECK (kind IN ('notify')),
    body_json  TEXT    NOT NULL,
    created_at INTEGER NOT NULL
) STRICT;

-- 古い順に送るために使う。
CREATE INDEX idx_pending_created ON pending_notifications (created_at);
