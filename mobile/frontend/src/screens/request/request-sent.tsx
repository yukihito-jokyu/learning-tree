import { Button } from "@learning-tree/ui/components/button";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";

type RequestSentProps = { title: string; onAgain: () => void };

// 送った後の表示（ui.md の更新通知の「送りました」、デザインの「PCに送りました」）。キューの画面（#79）はまだ無いので、
// 「キューを見る」と作成キューの何番目かは出さず、「続けて頼む」だけを置く（作業役の案（人の確認待ち、#77））
export function RequestSent({ title, onAgain }: RequestSentProps) {
  return (
    <div className="flex flex-col gap-3">
      <output className="flex flex-col items-center gap-3 px-2 pt-12 pb-4 text-center">
        <CircleCheckIcon className="size-14 text-success" />
        <h2 className="text-heading">PCに送りました</h2>
        <p className="text-body">「{title}」をPCの作成キューに入れました。</p>
      </output>
      <Button variant="outline" onClick={onAgain} className="w-full">
        続けて頼む
      </Button>
    </div>
  );
}
