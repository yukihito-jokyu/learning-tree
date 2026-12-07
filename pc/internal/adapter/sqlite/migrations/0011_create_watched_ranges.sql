-- PC アプリで再生した範囲（設計書 data.md の watched_ranges）。重なる範囲と隣り合う範囲は、保存の前に中核が1行にまとめる。
-- end_ms が動画の duration_ms 以下であることは、中核が保存の前に確かめる（列の CHECK では videos の行を見られないため）。
-- 主キーの先頭が video_id なので、動画ごとに読むための索引は作らない。
CREATE TABLE watched_ranges (
    video_id TEXT    NOT NULL REFERENCES videos (id) ON DELETE CASCADE,
    start_ms INTEGER NOT NULL CHECK (start_ms >= 0),
    end_ms   INTEGER NOT NULL,
    PRIMARY KEY (video_id, start_ms),
    CHECK (end_ms > start_ms)
) STRICT;
