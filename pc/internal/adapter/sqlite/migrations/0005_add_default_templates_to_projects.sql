-- プロジェクトの種類ごとの既定のテンプレート（設計書 data.md の projects の default_root_template_id・default_derive_template_id）。
-- NULL は選んでいないことを表す。種類が合うか・保存済みかは中核が確かめる（列の CHECK では別の表を見られないため）。
-- どれかのプロジェクトの既定になっているテンプレートは消せないよう、ON DELETE RESTRICT にする。
ALTER TABLE projects ADD COLUMN default_root_template_id TEXT REFERENCES templates (id) ON DELETE RESTRICT;

ALTER TABLE projects ADD COLUMN default_derive_template_id TEXT REFERENCES templates (id) ON DELETE RESTRICT;

-- テンプレートを消すときの参照の確かめと、既定にしているプロジェクトを探すのに使う。
CREATE INDEX idx_projects_default_root_template ON projects (default_root_template_id);

CREATE INDEX idx_projects_default_derive_template ON projects (default_derive_template_id);
