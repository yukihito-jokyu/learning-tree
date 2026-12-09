import { Badge } from "@learning-tree/ui/components/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@learning-tree/ui/components/table";
import { formatDate, formatTime } from "@learning-tree/ui/lib/format";
import type { PublicationResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { publicationBadge } from "./publication-state";

type PublicationTableProps = {
  publications: PublicationResponse[];
  selectedId: string;
  onSelect: (projectId: string) => void;
};

// プロジェクトごとの公開の状態の表（デザインの Publish.dc.html）。行を選ぶと右の欄にそのプロジェクトを出す。
// 列はプロジェクト・状態・まだ載っていない本数・最後に反映した日時（ui.md の項目）
export function PublicationTable({ publications, selectedId, onSelect }: PublicationTableProps) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>プロジェクト</TableHead>
          <TableHead>状態</TableHead>
          <TableHead className="text-right">まだ載っていない動画</TableHead>
          <TableHead>最後に反映</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {publications.map((publication) => {
          const selected = publication.projectId === selectedId;
          const status = publicationBadge(publication.state, publication.pendingCount);
          return (
            <TableRow
              key={publication.projectId}
              data-state={selected ? "selected" : undefined}
              onClick={() => {
                onSelect(publication.projectId);
              }}
              className="cursor-pointer"
            >
              <TableCell className="py-2 whitespace-normal">
                <button
                  type="button"
                  aria-current={selected ? "true" : undefined}
                  className="rounded-sm text-left text-body font-bold outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  {publication.projectName}
                </button>
              </TableCell>
              <TableCell>
                <Badge kind={status.badge}>{status.label}</Badge>
              </TableCell>
              <TableCell className="text-right">{`${publication.pendingCount}本`}</TableCell>
              <TableCell className="text-muted-foreground">
                {publication.lastReflectedAt === null
                  ? "—"
                  : `${formatDate(publication.lastReflectedAt)} ${formatTime(publication.lastReflectedAt)}`}
              </TableCell>
            </TableRow>
          );
        })}
      </TableBody>
    </Table>
  );
}
