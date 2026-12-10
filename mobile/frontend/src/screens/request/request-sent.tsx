import { Button } from "@learning-tree/ui/components/button";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";

// duplicate は、送れたか分からなかった前の依頼が PC に入っていて、PC がその依頼を返したか
type RequestSentProps = { title: string; duplicate: boolean; onAgain: () => void };

// 送った後の表示（ui.md の更新通知の「送りました」、デザインの「PCに送りました」）。キューの画面（#79）はまだ無いので、
// 「キューを見る」と作成キューの何番目かは出さず、「続けて頼む」だけを置く（人が決めた（2026-12-10、PR #270 の質問で答えた））。
// 前の依頼が入っていたときは、そう示す（人が決めた（2026-12-10、PR #270 の質問で答えた））
export function RequestSent({ title, duplicate, onAgain }: RequestSentProps) {
  return (
    <div className="flex flex-col gap-3">
      <output className="flex flex-col items-center gap-3 px-2 pt-12 pb-4 text-center">
        <CircleCheckIcon className="size-14 text-success" />
        <h2 className="text-heading">PCに送りました</h2>
        <p className="text-body">
          {duplicate
            ? `前に送った「${title}」がPCに入っていました。同じ依頼は2つ入れていません。`
            : `「${title}」をPCの作成キューに入れました。`}
        </p>
      </output>
      <Button variant="outline" onClick={onAgain} className="w-full">
        続けて頼む
      </Button>
    </div>
  );
}
