-- 作成の AI ごとの既定のモデル（設計書 data.md の app_settings の default_model_claude_code・default_model_codex）を key に足す。
-- key の一覧は CHECK にあり、SQLite の ALTER TABLE では CHECK を変えられないので、表を作り直す（data.md の移行手順）。
-- 新しい key を CHECK に足した表を別の名前で作り、今の行をすべて写し、古い表を消して新しい表の名前を app_settings に変える。
-- 移行はまとめて1つのトランザクションで流す（migrate.go）。
CREATE TABLE app_settings_new (
    key   TEXT NOT NULL PRIMARY KEY CHECK (
        key IN (
            'theme',
            'projects_root',
            'relay_url',
            'pc_id',
            'default_agent',
            'default_model_claude_code',
            'default_model_codex',
            'default_voice',
            'default_export',
            'add_origin_scene',
            'auto_advance_queue',
            'voicevox_url'
        )
    ),
    value TEXT NOT NULL CHECK (length(value) <= 1000)
) STRICT;

INSERT INTO app_settings_new (key, value)
SELECT
    key,
    value
FROM app_settings;

DROP TABLE app_settings;

ALTER TABLE app_settings_new RENAME TO app_settings;
