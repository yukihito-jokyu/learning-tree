import { Badge } from "@learning-tree/ui/components/badge";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import type { QueueRow } from "./use-queue";
import { QueueLog } from "./queue-log";
import { useQueueDetail } from "./use-queue-detail";

type QueueDetailProps = {
  row: QueueRow;
};

// 選んだ依頼の中身。並びはデザインの Queue.dc.html の右の枠。失敗は error_summary を、作成中は段階・始まってからの時間・
// 作成の AI の最後の1行を、待ちで AI とつながっていないときと上限のときはその旨と戻る時刻を示す（ui.md の「表示状態」）。
// 操作（順番を変える・指示文を直す・取り消す・もう一度試す）は、それぞれの issue で足す
export function QueueDetail({ row }: QueueDetailProps) {
  const { request } = row;
  const { facts, running, waiting, log } = useQueueDetail(row);
  return (
    <aside
      aria-label="選んだ依頼"
      className="flex min-w-0 grow basis-80 flex-col gap-3.5 rounded-lg border border-border bg-card p-5"
    >
      <Badge kind={row.status.badge} className="self-start">
        {row.status.label}
      </Badge>
      <div className="flex flex-col gap-1">
        <h2 className="text-heading">{row.title}</h2>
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
      <div className="mt-auto flex flex-col gap-2.5">
        <Button variant="outline" aria-expanded={log.open} aria-controls="queue-log" onClick={log.toggle}>
          {log.open ? "ログを閉じる" : "ログを見る"}
        </Button>
        {log.open ? <QueueLog id="queue-log" log={log} /> : null}
      </div>
    </aside>
  );
}
