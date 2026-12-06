import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { ClockIcon } from "@learning-tree/ui/icons/clock";
import { QueueDetail } from "./queue-detail";
import { QueueTable } from "./queue-table";
import { queueFilters, useQueue } from "./use-queue";

type QueueContentProps = {
  requests: readonly RequestResponse[];
};

// 依頼のある作成キューの中身。絞り込みと件数の下に、依頼の一覧と選んだ依頼の中身を並べる
export function QueueContent({ requests }: QueueContentProps) {
  const { filter, changeFilter, rows, selected, select } = useQueue(requests);
  return (
    <>
      <div className="flex flex-wrap items-center gap-3">
        <SegmentedControl
          legend="絞り込み"
          name="queue-filter"
          options={queueFilters}
          value={filter}
          onValueChange={changeFilter}
          className="w-110 max-w-full"
        />
        <span className="text-label text-muted-foreground">{rows.length}件</span>
      </div>
      {selected === undefined ? (
        <EmptyState
          icon={<ClockIcon className="size-8" />}
          title="ここに出る依頼はありません"
          description="絞り込みを「すべて」にすると、ほかの依頼が見えます。"
        />
      ) : (
        <div className="flex flex-wrap items-start gap-6">
          <section aria-label="依頼の一覧" className="min-w-0 grow-999 basis-140">
            <QueueTable rows={rows} selectedId={selected.request.id} onSelect={select} />
          </section>
          <QueueDetail requests={requests} row={selected} />
        </div>
      )}
    </>
  );
}
