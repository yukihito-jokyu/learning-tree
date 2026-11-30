-- アプリ全体の設定（設計書 data.md の app_settings）。秘密の値はここに置かない。
CREATE TABLE app_settings (
    key   TEXT NOT NULL PRIMARY KEY CHECK (
        key IN (
            'theme',
            'projects_root',
            'relay_url',
            'pc_id',
            'default_agent',
            'default_voice',
            'default_export',
            'add_origin_scene',
            'auto_advance_queue',
            'voicevox_url'
        )
    ),
    value TEXT NOT NULL CHECK (length(value) <= 1000)
) STRICT;
