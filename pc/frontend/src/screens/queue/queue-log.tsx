import { Button } from "@learning-tree/ui/components/button";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import type { LogLine } from "./use-queue-detail";

type QueueLogProps = {
  id: string;
  log: {
    lines: readonly LogLine[];
    pending: boolean;
    failed: boolean;
    retry: () => void;
  };
};

// 依頼のログ。並びはデザインの Queue.dc.html のログの行（左に時刻、右に文。失敗の行は赤の太字）。
// 作成中は行が増えるたびに読み直す。長いときは枠の中だけをスクロールする
export function QueueLog({ id, log }: QueueLogProps) {
  if (log.pending) {
    return <Skeleton id={id} className="h-24 rounded-lg" />;
  }
  if (log.failed) {
    return (
      <div id={id} className="flex items-center gap-3 text-label">
        <span className="grow text-destructive">ログを読めませんでした。</span>
        <Button variant="outline" onClick={log.retry}>
          もう一度読む
        </Button>
      </div>
    );
  }
  if (log.lines.length === 0) {
    return (
      <p id={id} className="text-label text-muted-foreground">
        まだログはありません。作り始めると、ここに作成のAIの様子が出ます。
      </p>
    );
  }
  return (
    <ol
      id={id}
      aria-label="ログ"
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- WKWebView はスクロールする要素を自動で Tab の止まり先にしない。キーボードだけでログをスクロールできるようにする
      tabIndex={0}
      className="flex max-h-80 flex-col overflow-y-auto rounded-lg border border-border bg-background px-3 outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      {log.lines.map((line) => (
        <li
          key={line.seq}
          className={`flex gap-3 border-t border-border py-2 text-caption first:border-t-0 ${line.error ? "font-bold text-destructive" : ""}`}
        >
          <span className="w-11 shrink-0 font-medium text-muted-foreground">{line.at}</span>
          <span className="min-w-0 break-words">
            {line.error ? <span className="sr-only">失敗：</span> : null}
            {line.message}
          </span>
        </li>
      ))}
    </ol>
  );
}
