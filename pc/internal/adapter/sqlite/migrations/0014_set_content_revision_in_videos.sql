-- 内容の版（設計書 data.md の videos.content_revision）を、完了時に1にする前に完了した行にも入れる。
-- 作成中（making）でない行のうち、内容の版が0のままの行を1にする（削除済みの行も、元に戻したときに手直しできるように含める）。
UPDATE videos SET content_revision = 1 WHERE state <> 'making' AND content_revision = 0;
