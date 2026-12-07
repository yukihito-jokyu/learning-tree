import { Badge } from "@learning-tree/ui/components/badge";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { QueueAgentSwitch } from "./queue-agent-switch";
import { QueueCancel } from "./queue-cancel";
import { QueueInstructionEdit } from "./queue-instruction-edit";
import { QueueReorder } from "./queue-reorder";
import type { QueueRow } from "./use-queue";
import { QueueLog } from "./queue-log";
import { useQueueDetail } from "./use-queue-detail";

type QueueDetailProps = {
  // 作成キューのすべての依頼。順番を変えるときに、待ちのいちばん上か下かを数えるのに使う
  requests: ReadonlyArray<QueueRow["request"]>;
  row: QueueRow;
  // 取り消せずに閉じたときの誤りの置き場（QueueContent が持つ）
  cancelNotice: Parameters<typeof QueueCancel>[0]["notice"];
};

// 選んだ依頼の中身。並びはデザインの Queue.dc.html の右の枠。失敗は error_summary を、作成中は段階・始まってからの時間・
// 作成の AI の最後の1行を、待ちで AI とつながっていないときと上限のときはその旨と戻る時刻を示す（ui.md の「表示状態」）。
// 待ちの依頼には「順番を変える」「指示文を直す」「AIを変える」を、待ち・作成中・失敗の依頼には「依頼を取り消す」を出す。
// もう一度試すは、その issue で足す。下の操作の区画は、デザインどおり「指示文を直す」と「ログを見る」を同じ行に並べ、
// デザインに無い「AIを変える」はその下に、「依頼を取り消す」はデザインどおりいちばん下に置く
export function QueueDetail({ requests, row, cancelNotice }: QueueDetailProps) {
  const { request } = row;
  const { facts, running, waiting, log, titleId } = useQueueDetail(row);
  return (
    <aside
      aria-label="選んだ依頼"
      className="flex min-w-0 grow basis-80 flex-col gap-3.5 rounded-lg border border-border bg-card p-5"
    >
      <Badge kind={row.status.badge} className="self-start">
        {row.status.label}
      </Badge>
      <div className="flex flex-col gap-1">
        {/* 取り消し中にした後のフォーカスの行き先。Tab では止まらない */}
        <h2
          id={titleId}
          tabIndex={-1}
          className="rounded-sm text-heading outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          {row.title}
        </h2>
        <span className="text-caption text-muted-foreground">{row.detail}</span>
      </div>
      {request.state === "failed" && request.errorSummary !== null ? (
        <Banner kind="destructive" title="作成に失敗しました" description={request.errorSummary} />
      ) : null}
      {waiting === undefined ? null : <Banner kind="warning" title={waiting.title} description={waiting.description} />}
      <dl className="flex flex-col gap-2 text-label">
        {facts.map((fact) => (
          <div key={fact.label} className="flex gap-2">
            <dt className="w-24 shrink-0 text-muted-foreground">{fact.label}</dt>
            <dd>{fact.value}</dd>
          </div>
        ))}
      </dl>
      {running === undefined || running.lastLine === "" ? null : (
        <div className="flex flex-col gap-1.5">
          <h3 className="text-caption font-bold">作成のAIの最後の1行</h3>
          {/* 1秒ごとに変わるので、読み上げの割り込みにはしない */}
          <p className="rounded-lg border border-border bg-background p-3 text-caption break-words">
            {running.lastLine}
          </p>
        </div>
      )}
      {request.instruction === null ? null : (
        <div className="flex flex-col gap-1.5">
          <h3 className="text-caption font-bold">AIへの指示文</h3>
          <p className="rounded-lg border border-border bg-background p-3 text-caption whitespace-pre-wrap">
            {request.instruction}
          </p>
        </div>
      )}
      {/* 待ちでなくなっても誤りを示せるよう、状態にかかわらず置く。選び直したら、前の依頼の誤りを残さないよう作り直す */}
      <QueueReorder key={request.id} requests={requests} request={request} />
      <div className="mt-auto flex flex-col gap-2.5">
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
        {log.open ? <QueueLog id="queue-log" log={log} /> : null}
        <QueueCancel key={`cancel-${request.id}`} request={request} title={row.title} notice={cancelNotice} />
      </div>
    </aside>
  );
}
