-- 折りたたんでいる枝（設計書 data.md の collapsed_branches）。1行が、マップで閉じている1本の枝。
-- video_id は枝の先の派生で、その派生と、そこから先の派生を隠す。元の動画（枝の無い動画）でないことは中核が保存の前に確かめる
-- （列の CHECK では videos の行を見られないため）。主キーの先頭が project_id なので、プロジェクトごとに読むための索引は作らない。
CREATE TABLE collapsed_branches (
    project_id TEXT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    video_id   TEXT NOT NULL REFERENCES videos (id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, video_id)
) STRICT;
