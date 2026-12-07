import { Button } from "@learning-tree/ui/components/button";
import { QueueAgentSwitch } from "./queue-agent-switch";
import { QueueCancel } from "./queue-cancel";
import { QueueInstructionEdit } from "./queue-instruction-edit";
import { QueueLog } from "./queue-log";
import type { QueueFilter, QueueRow } from "./use-queue";
import type { CancelNotice } from "./use-queue-cancel";
import type { useQueueDetail } from "./use-queue-detail";
import { useQueueRetry } from "./use-queue-retry";

type QueueActionsProps = {
  row: QueueRow;
  // ログの開け閉めと行（useQueueDetail が持つ）
  log: ReturnType<typeof useQueueDetail>["log"];
  // 取り消せずに閉じたときと、もう一度試せなかったときの誤りの置き場（QueueContent が持つ）
  notice: CancelNotice;
  // 今の絞り込み。もう一度試した後のフォーカスの行き先を決める
  filter: QueueFilter;
};

// 選んだ依頼の右の枠の下の操作の区画。待ちの依頼には「指示文を直す」「AIを変える」を、待ち・作成中・失敗の依頼には
// 「依頼を取り消す」を、失敗した依頼には「もう一度試す」を出す。並びはデザインの Queue.dc.html どおり「もう一度試す」をいちばん上に、
// 「指示文を直す」と「ログを見る」を同じ行に並べ、デザインに無い「AIを変える」はその下に、「依頼を取り消す」はいちばん下に置く。
// ログを開いているときは、デザインのログの枠の下と同じく、ログの下にも「もう一度試す」を置く（ログを読んでから試せるように）。
// 判断は use-queue-retry.ts と、それぞれの操作のフック
export function QueueActions({ row, log, notice, filter }: QueueActionsProps) {
  const { request } = row;
  const retry = useQueueRetry({ request, title: row.title, notice, filter });
  const retryButton = retry.retryable ? (
    <Button className="w-full" pending={retry.pending} onClick={retry.retry}>
      もう一度試す
    </Button>
  ) : null;
  return (
    <div className="mt-auto flex flex-col gap-2.5">
      {retryButton}
      <div className="flex flex-wrap gap-2.5">
        <QueueInstructionEdit key={`instruction-${request.id}`} request={request} />
        <Button
          variant="outline"
          className="flex-1"
          aria-expanded={log.open}
          aria-controls="queue-log"
          onClick={log.toggle}
        >
          {log.open ? "ログを閉じる" : "ログを見る"}
        </Button>
      </div>
      <QueueAgentSwitch key={`agent-${request.id}`} request={request} />
      {log.open ? (
        <>
          <QueueLog id="queue-log" log={log} />
          {retryButton}
        </>
      ) : null}
      <QueueCancel key={`cancel-${request.id}`} request={request} title={row.title} notice={notice} />
    </div>
  );
}
