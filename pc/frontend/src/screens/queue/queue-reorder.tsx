import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { ChevIcon } from "@learning-tree/ui/icons/chev";
import { useQueueReorder } from "./use-queue-reorder";

type QueueReorderProps = {
  requests: readonly RequestResponse[];
  request: RequestResponse;
};

// 待ちの依頼の「順番を変える」。並びはデザインの Queue.dc.html の右の枠（文と、上げる・下げるのアイコンのボタン）。
// ボタンはキーボードでも押せ、端では aria-disabled にしてフォーカスを残す（判断は use-queue-reorder.ts）
export function QueueReorder({ requests, request }: QueueReorderProps) {
  const { canMoveUp, canMoveDown, pending, banner, moveUp, moveDown } = useQueueReorder(requests, request);
  const buttonClass = "w-12 px-0 aria-disabled:cursor-not-allowed aria-disabled:opacity-50";
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <span className="flex-auto text-caption text-muted-foreground">順番を変える</span>
        <Button
          variant="outline"
          aria-label="順番を1つ上げる"
          aria-disabled={!canMoveUp || pending ? true : undefined}
          className={buttonClass}
          onClick={moveUp}
        >
          <ChevIcon className="size-5 -rotate-90" />
        </Button>
        <Button
          variant="outline"
          aria-label="順番を1つ下げる"
          aria-disabled={!canMoveDown || pending ? true : undefined}
          className={buttonClass}
          onClick={moveDown}
        >
          <ChevIcon className="size-5 rotate-90" />
        </Button>
      </div>
      {banner === null ? null : <Banner kind="destructive" title={banner.title} description={banner.description} />}
    </div>
  );
}
