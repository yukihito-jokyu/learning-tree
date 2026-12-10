-- スマホから頼んだ依頼の2列（設計書 data.md の requests の device_id・client_request_id）と、その一意の制約と
-- CHECK(origin='pc' OR device_id IS NOT NULL)。0007 で、参照先の devices を作るスマホの issue の移行で足すとした分。
-- 表を作り直さずに列を足す。足す列の CHECK は、前からある行（どれも origin=pc）でも確かめられる。
-- 一意の制約は、どちらかが NULL の行（PC の依頼）を重複と比べない。
-- ON DELETE SET NULL と CHECK は、スマホの依頼が残るあいだ devices の行を消すと両立しない（NULL にすると CHECK に落ち、
-- 消す方が失敗する）。どちらも data.md のとおりに置いた。devices の行は外しても消さず（revoked_at を書く）、行を消す処理は
-- 無いので、今は起きない。行を消す処理を足すときは、先にスマホの依頼の扱いを決める（人が決めた（2026-12-10、PR #270 の質問で答えた））。
ALTER TABLE requests ADD COLUMN device_id TEXT REFERENCES devices (id) ON DELETE SET NULL CHECK (
    origin = 'pc' OR device_id IS NOT NULL
);

ALTER TABLE requests ADD COLUMN client_request_id TEXT;

CREATE UNIQUE INDEX idx_requests_device_client ON requests (device_id, client_request_id);
