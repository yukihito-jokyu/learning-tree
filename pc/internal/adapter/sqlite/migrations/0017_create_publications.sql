-- プロジェクトの公開（設計書 publish/data.md の publications・publication_roots・published_videos）。
-- 合言葉は塩付きのハッシュだけを持ち、合言葉そのものは持たない（設計書の判断「合言葉はPCアプリが自動で作る」）。
CREATE TABLE publications (
    project_id            TEXT    NOT NULL PRIMARY KEY REFERENCES projects (id) ON DELETE CASCADE,
    state                 TEXT    NOT NULL DEFAULT 'unpublished' CHECK (
        state IN ('unpublished', 'preparing', 'published', 'updating', 'stopping')
    ),
    scope                 TEXT    NOT NULL DEFAULT 'all' CHECK (scope IN ('all', 'selected')),
    viewer                TEXT    NOT NULL DEFAULT 'link' CHECK (viewer IN ('link', 'passphrase')),
    passphrase_salt       BLOB    CHECK (passphrase_salt IS NULL OR length(passphrase_salt) = 16),
    passphrase_iterations INTEGER CHECK (
        passphrase_iterations IS NULL OR passphrase_iterations BETWEEN 1000 AND 100000
    ),
    passphrase_hash       BLOB    CHECK (passphrase_hash IS NULL OR length(passphrase_hash) = 32),
    slug                  TEXT    NOT NULL UNIQUE CHECK (length(slug) = 12),
    run_id                TEXT,
    map_revision          INTEGER NOT NULL DEFAULT 0 CHECK (map_revision >= 0),
    last_reflected_at     INTEGER,
    revision              INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
    CHECK (viewer = 'link' OR passphrase_hash IS NOT NULL)
) STRICT;

-- 範囲が選んだ元の動画のときの元の動画の一覧。「公開する・反映する」で全て置き換える。
CREATE TABLE publication_roots (
    project_id TEXT NOT NULL REFERENCES publications (project_id) ON DELETE CASCADE,
    video_id   TEXT NOT NULL REFERENCES videos (id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, video_id)
) STRICT;

-- 最後に反映した動画の一覧。動画の行が消えても一覧は残すので、video_id は外部参照にしない。
CREATE TABLE published_videos (
    project_id                  TEXT    NOT NULL REFERENCES publications (project_id) ON DELETE CASCADE,
    video_id                    TEXT    NOT NULL,
    youtube_video_id            TEXT    NOT NULL,
    title_at_reflect            TEXT    NOT NULL,
    content_revision_at_reflect INTEGER NOT NULL,
    reflected_at                INTEGER NOT NULL,
    PRIMARY KEY (project_id, video_id)
) STRICT;

-- YouTube に最後に送った題（「<」と「>」を全角にしたもの）。上げたときと題を変え終えたときに書き、反映で今の題と比べて
-- 題を変える依頼を作るのに使う。前から上げていた行は NULL（記録していない）。
ALTER TABLE youtube_uploads ADD COLUMN title TEXT;
