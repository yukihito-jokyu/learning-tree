-- 全プロジェクトで共有する指示文のテンプレート（設計書 data.md の templates）。
-- 名前は下書きでは空でもよく、保存済みでは1文字以上にする。長さの文字は設計書（data.md の templates.length_label）のとおり100文字以下にする。
CREATE TABLE templates (
    id           TEXT    NOT NULL PRIMARY KEY CHECK (length(id) = 36),
    kind         TEXT    NOT NULL CHECK (kind IN ('root', 'derive')),
    name         TEXT    NOT NULL DEFAULT '' CHECK (
        length(name) <= 100
        AND (state = 'draft' OR length(name) >= 1)
    ),
    description  TEXT    NOT NULL DEFAULT '' CHECK (length(description) <= 1000),
    length_label TEXT    NOT NULL DEFAULT '' CHECK (length(length_label) <= 100),
    body         TEXT    NOT NULL DEFAULT '' CHECK (length(body) <= 4000),
    state        TEXT    NOT NULL DEFAULT 'draft' CHECK (state IN ('draft', 'saved')),
    revision     INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
    created_at   INTEGER NOT NULL,
    updated_at   INTEGER NOT NULL
) STRICT;

CREATE INDEX idx_templates_kind_state ON templates (kind, state);
