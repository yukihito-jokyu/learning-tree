-- 元の動画と派生（設計書 data.md の videos）。
-- 派生の3列（parent_video_id・cut_time_ms・term）は、どれも NULL（元の動画）か、どれも値を持つ（派生）。
-- 親子が同じプロジェクトにあるかは中核が保存の前に確かめる（列の CHECK では別の行を見られないため）。
CREATE TABLE videos (
    id               TEXT    NOT NULL PRIMARY KEY CHECK (length(id) = 36),
    project_id       TEXT    NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    parent_video_id  TEXT    REFERENCES videos (id) ON DELETE CASCADE,
    cut_time_ms      INTEGER CHECK (cut_time_ms >= 0),
    term             TEXT    CHECK (length(term) BETWEEN 1 AND 100),
    title            TEXT    NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
    folder_name      TEXT    NOT NULL,
    state            TEXT    NOT NULL DEFAULT 'making' CHECK (state IN ('making', 'ready', 'deleted')),
    duration_ms      INTEGER CHECK (duration_ms >= 1),
    content_revision INTEGER NOT NULL DEFAULT 0 CHECK (content_revision >= 0),
    mp4_revision     INTEGER,
    needs_cut_check  INTEGER NOT NULL DEFAULT 0 CHECK (needs_cut_check IN (0, 1)),
    deleted_at       INTEGER,
    delete_group_id  TEXT,
    revision         INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
    created_at       INTEGER NOT NULL,
    updated_at       INTEGER NOT NULL,
    voice            TEXT,
    title_edited     INTEGER NOT NULL DEFAULT 0 CHECK (title_edited IN (0, 1)),
    CHECK (
        (parent_video_id IS NULL) = (cut_time_ms IS NULL)
        AND (parent_video_id IS NULL) = (term IS NULL)
    ),
    CHECK ((state = 'deleted') = (deleted_at IS NOT NULL)),
    CHECK ((state = 'deleted') = (delete_group_id IS NOT NULL)),
    CHECK ((state = 'ready') = (duration_ms IS NOT NULL) OR state = 'deleted')
) STRICT;

CREATE INDEX idx_videos_parent ON videos (parent_video_id);

CREATE INDEX idx_videos_project_state ON videos (project_id, state);

CREATE INDEX idx_videos_delete_group ON videos (delete_group_id);
