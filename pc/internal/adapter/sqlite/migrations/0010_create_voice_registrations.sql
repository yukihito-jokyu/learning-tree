-- 声の登録と、その同意の記録（設計書 voice/data.md の voice_registrations）。録音と声の本体は local-tts のデータのフォルダにある。
-- registering の行は表の中で1件までとし、行を作る書込みのトランザクションの中で数えて確かめる。件数が少ないので索引は作らない。
CREATE TABLE voice_registrations (
    id                TEXT    NOT NULL PRIMARY KEY CHECK (length(id) = 36),
    name              TEXT    NOT NULL UNIQUE CHECK (
        length(name) BETWEEN 1 AND 40 AND name NOT GLOB '*[^A-Za-z0-9_-]*'
    ),
    engine            TEXT    NOT NULL CHECK (engine IN ('voxcpm2', 'omnivoice')),
    recording_seconds REAL    NOT NULL CHECK (recording_seconds BETWEEN 5 AND 30),
    transcript        TEXT    NOT NULL CHECK (length(transcript) BETWEEN 1 AND 500),
    consent_text      TEXT    NOT NULL CHECK (length(consent_text) >= 1),
    consented_at      INTEGER NOT NULL,
    state             TEXT    NOT NULL DEFAULT 'registering' CHECK (state IN ('registering', 'registered', 'failed')),
    error             TEXT    NOT NULL DEFAULT '' CHECK (length(error) <= 2000),
    created_at        INTEGER NOT NULL,
    updated_at        INTEGER NOT NULL
) STRICT;
