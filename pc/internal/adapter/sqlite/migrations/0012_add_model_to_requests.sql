-- 作成の依頼の作成の AI のモデル（設計書 data.md の requests.model）。前からある行は NULL（指定しない）になる。
-- 空の文字列は依頼に入れず、作成の AI が要る依頼（agent がある行）だけに許す。
ALTER TABLE requests ADD COLUMN model TEXT NULL CHECK (model IS NULL OR (agent IS NOT NULL AND model <> ''));
