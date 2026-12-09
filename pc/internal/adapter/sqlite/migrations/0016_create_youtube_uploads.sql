-- YouTube に上げた動画（設計書 publish/data.md の youtube_uploads）。動画の行が消えても残すので、video_id と project_id は
-- 外部参照にしない。current が 1 の行が動画ごとに1つだけであることは、中核が同じトランザクションで前の行を 0 にして守る。
-- 削除しない（YouTube の動画を消さない決定に合わせる）。
CREATE TABLE youtube_uploads (
    youtube_video_id   TEXT    NOT NULL PRIMARY KEY,
    video_id           TEXT    NOT NULL,
    project_id         TEXT    NOT NULL,
    content_revision   INTEGER NOT NULL,
    privacy            TEXT    NOT NULL DEFAULT 'unlisted' CHECK (privacy IN ('unlisted', 'private')),
    current            INTEGER NOT NULL DEFAULT 1 CHECK (current IN (0, 1)),
    uploaded_at        INTEGER NOT NULL,
    privacy_changed_at INTEGER
) STRICT;

-- 動画の再生の切り替えと上げ直しの判定に使う。
CREATE INDEX idx_youtube_video ON youtube_uploads (video_id, current);
