import { Badge } from "@learning-tree/ui/components/badge";
import { Banner } from "@learning-tree/ui/components/banner";
import { formatDate, formatTime } from "@learning-tree/ui/lib/format";
import type { QueueRow } from "./use-queue";

type QueueDetailProps = {
  row: QueueRow;
};

// 選んだ依頼の中身。並びはデザインの Queue.dc.html の右の枠。失敗は error_summary を示す（ui.md の「表示状態」）。
// 操作（順番を変える・指示文を直す・取り消す・もう一度試す）は、それぞれの issue で足す。ログと作成中の段階・経過時間・
// AI の最後の1行は #31、AI とつながっていないときと上限のときの表示は #27 で足す
export function QueueDetail({ row }: QueueDetailProps) {
  const { request } = row;
  const facts = [
    { label: "依頼元", value: row.origin },
    { label: "作成のAI", value: row.agent },
    { label: "依頼した時刻", value: `${formatDate(request.createdAt)} ${formatTime(request.createdAt)}` },
  ].filter((fact) => fact.value !== "");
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
      <dl className="flex flex-col gap-2 text-label">
        {facts.map((fact) => (
          <div key={fact.label} className="flex gap-2">
            <dt className="w-24 shrink-0 text-muted-foreground">{fact.label}</dt>
            <dd>{fact.value}</dd>
          </div>
        ))}
      </dl>
      {request.instruction === null ? null : (
        <div className="flex flex-col gap-1.5">
          <h3 className="text-caption font-bold">AIへの指示文</h3>
          <p className="rounded-lg border border-border bg-background p-3 text-caption whitespace-pre-wrap">
            {request.instruction}
          </p>
        </div>
      )}
    </aside>
  );
}
