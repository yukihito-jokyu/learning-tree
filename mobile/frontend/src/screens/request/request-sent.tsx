import { Button } from "@learning-tree/ui/components/button";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";

// duplicate は、送れたか分からなかった前の依頼が PC に入っていて、今の中身はそれと違ったか（直した中身はまだ送っていない）
type RequestSentProps = { title: string; duplicate: boolean; onAgain: () => void };

// 送った後の表示（ui.md の更新通知の「送りました」、デザインの「PCに送りました」）。キューの画面（#79）はまだ無いので、
// 「キューを見る」と作成キューの何番目かは出さず、「続けて頼む」だけを置く（人が決めた（2026-12-10、PR #270 の質問で答えた））。
// 前の依頼が入っていて中身を直していたときは、前の依頼が入っていたことと、直した中身はまだ送っていないことを示し、入力へ戻す
// （人が決めた（2026-12-10、PR #270 の質問で答えた）。ボタンの文「入力に戻る」は作業役の案（人の確認待ち、#77））
export function RequestSent({ title, duplicate, onAgain }: RequestSentProps) {
  return (
    <div className="flex flex-col gap-3">
      <output className="flex flex-col items-center gap-3 px-2 pt-12 pb-4 text-center">
        <CircleCheckIcon className="size-14 text-success" />
        <h2 className="text-heading">{duplicate ? "前に送った依頼が入っていました" : "PCに送りました"}</h2>
        <p className="text-body">
          {duplicate
            ? "直した中身はまだ送っていません。入力に戻って、もう一度送ってください。"
            : `「${title}」をPCの作成キューに入れました。`}
        </p>
      </output>
      <Button variant="outline" onClick={onAgain} className="w-full">
        {duplicate ? "入力に戻る" : "続けて頼む"}
      </Button>
    </div>
  );
}
