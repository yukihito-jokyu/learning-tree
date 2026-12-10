import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";
import { requestListQueryOptions } from "../../queries/request";
import { queuePlace } from "../queue/queue-rows";

// duplicate は、送れたか分からなかった前の依頼が PC に入っていて、今の中身はそれと違ったか（直した中身はまだ送っていない）。
// requestId は PC が返した依頼の ID。作成キューを読み直して、待ちの何番目に入ったかを探す
type RequestSentProps = { title: string; duplicate: boolean; requestId: string; onAgain: () => void };

// 送った後の表示（ui.md の更新通知の「送りました」、デザインの「PCに送りました」）。キューの画面（#79）はまだ無いので、
// 「キューを見る」と作成キューの何番目かは出さず、「続けて頼む」だけを置く（人が決めた（2026-12-10、PR #270 の質問で答えた））。
// #79 でキューの画面ができたので、デザインどおり「キューを見る」を置き、作成キューの何番目に入ったかを示す。何番目かが
// 分からなければ、前の文のままにする（人が決めた（2026-12-10、PR #276 の質問で答えた））。
// 前の依頼が入っていて中身を直していたときは、前の依頼が入っていたことと、直した中身はまだ送っていないことを示し、入力へ戻す
// （ボタンの文「入力に戻る」を含め人が決めた（2026-12-10、PR #270 の質問で答えた））
export function RequestSent({ title, duplicate, requestId, onAgain }: RequestSentProps) {
  // 送ると作成キューを読み直す（useCreateRequestMutation）。読めない・もう作成中なら何番目かは分からない
  const queue = useQuery(requestListQueryOptions());
  const place = queue.isSuccess ? queuePlace(queue.data?.items ?? [], requestId) : undefined;
  const added =
    place === undefined
      ? `「${title}」をPCの作成キューに入れました。`
      : `「${title}」は作成キューの${String(place)}番目に入りました。`;
  return (
    <div className="flex flex-col gap-3">
      <output className="flex flex-col items-center gap-3 px-2 pt-12 pb-4 text-center">
        <CircleCheckIcon className="size-14 text-success" />
        <h2 className="text-heading">{duplicate ? "前に送った依頼が入っていました" : "PCに送りました"}</h2>
        <p className="text-body">
          {duplicate ? "直した中身はまだ送っていません。入力に戻って、もう一度送ってください。" : added}
        </p>
      </output>
      {duplicate ? null : (
        <Link to="/queue" className={buttonVariants({ className: "w-full" })}>
          キューを見る
        </Link>
      )}
      <Button variant="outline" onClick={onAgain} className="w-full">
        {duplicate ? "入力に戻る" : "続けて頼む"}
      </Button>
    </div>
  );
}
