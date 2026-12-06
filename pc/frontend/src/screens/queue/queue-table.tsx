import { Badge } from "@learning-tree/ui/components/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@learning-tree/ui/components/table";
import { formatDate, formatTime } from "@learning-tree/ui/lib/format";
import type { QueueRow } from "./use-queue";

type QueueTableProps = {
  rows: readonly QueueRow[];
  selectedId: string | undefined;
  onSelect: (id: string) => void;
};

// 依頼の一覧（ui.md の「依頼の一覧（状態・順番・依頼元・依頼した時刻）」）。並びはデザインの Queue.dc.html。
// 行のどこを押しても選べる（デザインの tr の onClick）。キーボードでは題のボタンに Tab で移って選ぶ。
// ボタンには onClick を付けず、押した（Enter・Space を含む）クリックが行へ伝わって1回だけ選ぶ。選んだ行は地の色と aria-current で示す
export function QueueTable({ rows, selectedId, onSelect }: QueueTableProps) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>順番</TableHead>
          <TableHead>動画</TableHead>
          <TableHead>依頼元</TableHead>
          <TableHead>状態</TableHead>
          <TableHead>依頼した時刻</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {rows.map((row) => {
          const selected = row.request.id === selectedId;
          return (
            <TableRow
              key={row.request.id}
              data-state={selected ? "selected" : undefined}
              onClick={() => {
                onSelect(row.request.id);
              }}
              className="cursor-pointer"
            >
              <TableCell className="text-caption text-muted-foreground">{row.order}</TableCell>
              <TableCell className="py-2 whitespace-normal">
                <button
                  type="button"
                  aria-current={selected ? "true" : undefined}
                  className="flex flex-col rounded-sm text-left outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <span className="text-body font-bold">{row.title}</span>
                  <span className="text-caption text-muted-foreground">{row.detail}</span>
                </button>
              </TableCell>
              <TableCell>{row.origin}</TableCell>
              <TableCell>
                <Badge kind={row.status.badge}>{row.status.label}</Badge>
              </TableCell>
              <TableCell className="text-muted-foreground">
                {formatDate(row.request.createdAt)} {formatTime(row.request.createdAt)}
              </TableCell>
            </TableRow>
          );
        })}
      </TableBody>
    </Table>
  );
}
