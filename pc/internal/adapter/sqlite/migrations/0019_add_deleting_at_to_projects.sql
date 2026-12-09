-- 削除中にした時刻（設計書 data.md の projects の deleting_at。UTC のミリ秒）。NULL は削除中でない。公開中のプロジェクトを
-- 削除すると、YouTube の動画を非公開にし終えてから行を消すので、それまで印を付けて一覧から隠す（人が決めた（2026-12-09、
-- #259 の質問で答えた））。
ALTER TABLE projects ADD COLUMN deleting_at INTEGER;
