import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { Tooltip } from "@learning-tree/ui/components/tooltip";
import { ChevIcon } from "@learning-tree/ui/icons/chev";
import type { QueueReorderOptions } from "./use-queue-reorder";
import { useQueueReorder } from "./use-queue-reorder";

// 待ちの依頼の「順番を変える」。並びはデザインの Queue.dc.html の右の枠（文と、上げる・下げるのアイコンのボタン）。
// ボタンは待ちの間だけ出し、キーボードでも押せ、端では aria-disabled にしてフォーカスを残す。
// 誤りは待ちでなくなっても出し続ける（判断は use-queue-reorder.ts）
export function QueueReorder({ requests, request }: QueueReorderOptions) {
  const { waiting, controlsRef, canMoveUp, canMoveDown, pending, error, bannerRef, moveUp, moveDown } = useQueueReorder(
    {
      requests,
      request,
    },
  );
  const buttonClass = "w-12 px-0 aria-disabled:cursor-not-allowed aria-disabled:opacity-50";
  return (
    <>
      {waiting ? (
        <div ref={controlsRef} className="flex items-center gap-2">
          <span className="flex-auto text-caption text-muted-foreground">順番を変える</span>
          {/* 枠の右端に並ぶので、吹き出しは右端にそろえる */}
          <Tooltip label="順番を1つ上げる" align="end">
            <Button
              variant="outline"
              aria-label="順番を1つ上げる"
              aria-disabled={!canMoveUp || pending ? true : undefined}
              className={buttonClass}
              onClick={moveUp}
            >
              <ChevIcon className="size-5 -rotate-90" />
            </Button>
          </Tooltip>
          <Tooltip label="順番を1つ下げる" align="end">
            <Button
              variant="outline"
              aria-label="順番を1つ下げる"
              aria-disabled={!canMoveDown || pending ? true : undefined}
              className={buttonClass}
              onClick={moveDown}
            >
              <ChevIcon className="size-5 rotate-90" />
            </Button>
          </Tooltip>
        </div>
      ) : null}
      {error === null ? null : (
        // 押したボタンが消えたときだけのフォーカスの行き先。Tab では止まらない
        <div
          ref={bannerRef}
          tabIndex={-1}
          className="rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <Banner kind="destructive" title={error.title} description={error.description} />
        </div>
      )}
    </>
  );
}
