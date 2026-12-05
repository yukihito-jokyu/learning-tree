-- 記録を消した後に、まだ消していないフォルダ（設計書 data.md の folder_deletions）。
CREATE TABLE folder_deletions (
    path       TEXT    NOT NULL PRIMARY KEY CHECK (length(path) >= 1),
    created_at INTEGER NOT NULL,
    attempts   INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0)
) STRICT;
