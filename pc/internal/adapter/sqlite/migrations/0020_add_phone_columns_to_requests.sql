-- スマホから頼んだ依頼の2列（設計書 data.md の requests の device_id・client_request_id）と、その一意の制約と
-- CHECK(origin='pc' OR device_id IS NOT NULL)。0007 で、参照先の devices を作るスマホの issue の移行で足すとした分。
-- 表を作り直さずに列を足す。足す列の CHECK は、前からある行（どれも origin=pc）でも確かめられる。
-- 一意の制約は、どちらかが NULL の行（PC の依頼）を重複と比べない。
ALTER TABLE requests ADD COLUMN device_id TEXT REFERENCES devices (id) ON DELETE SET NULL CHECK (
    origin = 'pc' OR device_id IS NOT NULL
);

ALTER TABLE requests ADD COLUMN client_request_id TEXT;

CREATE UNIQUE INDEX idx_requests_device_client ON requests (device_id, client_request_id);
