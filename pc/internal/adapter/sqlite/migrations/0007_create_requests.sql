-- 作成の依頼（設計書 data.md の requests）。指示文は作った時点の写しで、テンプレートを直しても変わらない。
-- スマホの2列（device_id・client_request_id）と、その一意の制約と CHECK(origin='pc' OR device_id IS NOT NULL) は、
-- 参照先の devices の表を作るスマホの issue の移行で足す。
-- テンプレートを消しても依頼は残すので、template_id は ON DELETE SET NULL にする。
CREATE TABLE requests (
    id             TEXT    NOT NULL PRIMARY KEY CHECK (length(id) = 36),
    project_id     TEXT    NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    video_id       TEXT    REFERENCES videos (id) ON DELETE SET NULL,
    kind           TEXT    NOT NULL CHECK (
        kind IN (
            'root_create',
            'derive_create',
            'export',
            'youtube_upload',
            'youtube_update',
            'instruct_fix',
            'apply_fix'
        )
    ),
    origin         TEXT    NOT NULL DEFAULT 'pc' CHECK (origin IN ('pc', 'phone')),
    template_id    TEXT    REFERENCES templates (id) ON DELETE SET NULL,
    agent          TEXT    CHECK (agent IS NULL OR agent IN ('claude_code', 'codex')),
    instruction    TEXT,
    params_json    TEXT    NOT NULL DEFAULT '{}',
    result_json    TEXT    NOT NULL DEFAULT '{}',
    state          TEXT    NOT NULL DEFAULT 'waiting' CHECK (
        state IN ('waiting', 'running', 'canceling', 'done', 'failed', 'canceled')
    ),
    queue_position INTEGER NOT NULL,
    publish_run_id TEXT,
    error_summary  TEXT,
    revision       INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
    created_at     INTEGER NOT NULL,
    started_at     INTEGER,
    finished_at    INTEGER,
    -- 作成の AI は、root_create・derive_create・instruct_fix では必須、ほかは NULL（data.md の requests.agent）
    CHECK (
        (kind IN ('root_create', 'derive_create', 'instruct_fix')) = (agent IS NOT NULL)
    ),
    CHECK (
        kind NOT IN ('root_create', 'derive_create', 'instruct_fix')
        OR instruction IS NOT NULL
    )
) STRICT;

CREATE INDEX idx_requests_state_position ON requests (state, queue_position);

CREATE INDEX idx_requests_run ON requests (publish_run_id);

CREATE INDEX idx_requests_video_state ON requests (video_id, state);

-- プロジェクトの削除で進行中の依頼を探すのと、参照の制約の確かめに使う。
CREATE INDEX idx_requests_project ON requests (project_id);

-- テンプレートを消すときに template_id を NULL にする行を探すのに使う。
CREATE INDEX idx_requests_template ON requests (template_id);
