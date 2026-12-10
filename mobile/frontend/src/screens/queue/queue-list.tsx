import type { UseQueryResult } from "@tanstack/react-query";
import { Badge } from "@learning-tree/ui/components/badge";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { ClockIcon } from "@learning-tree/ui/icons/clock";
import type { RequestListResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { LoadError } from "../app-shell/load-error";
import { RowLink } from "../app-shell/row-link";
import type { QueueRow } from "./queue-rows";

type QueueListProps = {
  requests: UseQueryResult<RequestListResponse | null>;
  rows: readonly QueueRow[];
};

// 読み込み中に並べる行の数（デザインの一覧の行の数）
const skeletonRows = 4;

// キューの画面の一覧。読み込み中・読めない・空・行の4つの表示。行はデザインどおり題・補足・状態の札で、選ぶと住所の検索の値に
// 依頼の ID を入れて下から出る枠を開く。履歴に積み、Android の戻るで枠だけを閉じる（人が決めた（2026-12-10、PR #276 の質問で答えた））
export function QueueList({ requests, rows }: QueueListProps) {
  if (requests.isPending) {
    return (
      <div className="flex flex-col gap-2">
        {Array.from({ length: skeletonRows }, (_, i) => (
          <Skeleton key={i} className="h-14 w-full" />
        ))}
      </div>
    );
  }
  if (requests.isError) {
    return <LoadError error={requests.error} onRetry={() => void requests.refetch()} />;
  }
  if (rows.length === 0) {
    return (
      <EmptyState
        icon={<ClockIcon className="size-10" />}
        title="作成中・待ち・失敗の依頼はありません"
        description="頼むと、ここに出ます。"
      />
    );
  }
  return (
    <ul className="flex flex-col">
      {rows.map((row) => (
        <li key={row.id}>
          <RowLink
            to="/queue"
            search={{ requestId: row.id }}
            label={row.title}
            description={row.detail}
            aside={<Badge kind={row.status.kind}>{row.status.label}</Badge>}
            className="px-0"
          />
        </li>
      ))}
    </ul>
  );
}
