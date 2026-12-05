-- プロジェクト（設計書 data.md の projects）。
-- 既定のテンプレートの2列（default_root_template_id・default_derive_template_id）は、参照先の templates の表を作る #26 の移行で足す。
CREATE TABLE projects (
    id          TEXT    NOT NULL PRIMARY KEY CHECK (length(id) = 36),
    name        TEXT    NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    description TEXT    NOT NULL DEFAULT '' CHECK (length(description) <= 1000),
    folder_path TEXT    NOT NULL UNIQUE,
    voice       TEXT    NOT NULL CHECK (
        voice GLOB 'voxcpm2:*'
        OR voice GLOB 'omnivoice:*'
        OR voice GLOB 'voicevox:*'
    ),
    revision    INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
    created_at  INTEGER NOT NULL,
    updated_at  INTEGER NOT NULL,
    opened_at   INTEGER NOT NULL
) STRICT;

CREATE INDEX idx_projects_opened ON projects (opened_at);
