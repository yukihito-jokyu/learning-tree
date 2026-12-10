import { Badge } from "@learning-tree/ui/components/badge";
import { Banner } from "@learning-tree/ui/components/banner";
import { BottomSheet } from "@learning-tree/ui/components/bottom-sheet";
import { Button } from "@learning-tree/ui/components/button";
import { useRef } from "react";
import type { RefObject } from "react";
import type { QueueRow } from "./queue-rows";
import { GoneSheet } from "./gone-sheet";
import { useQueueSheet } from "./use-queue-sheet";

type QueueSheetProps = {
  // 選んだ依頼の今の行。読み直して一覧から消えたら undefined
  row: QueueRow | undefined;
  onClose: () => void;
  // 閉じたときに、選んだ行が消えていたらフォーカスを移す先（画面の題「キュー」）
  focusAfterClose: RefObject<HTMLElement | null>;
};

// 確かめを出したら「やめる」へフォーカスを移す。押した「依頼を取り消す」が無くなるため。フックの外に置いて同じ関数のままにする
const focusNode = (node: HTMLButtonElement | null) => {
  node?.focus();
};

// キューの画面で選んだ依頼の、下から出る枠（デザインの PhoneRequest2.dc.html のキューの sheet）。状態の札・題・補足、失敗の要約、
// 「もう一度試す」「依頼を取り消す」「閉じる」を置き、取り消すは枠の中で確かめてから送る
export function QueueSheet({ row: current, onClose, focusAfterClose }: QueueSheetProps) {
  // 閉じるのは1回だけ。「閉じる」を続けて押したときなどに、2回戻らないようにする
  const closed = useRef(false);
  const close = () => {
    if (!closed.current) {
      closed.current = true;
      onClose();
    }
  };
  const sheet = useQueueSheet({ row: current, onClose: close });
  const { row } = sheet;
  if (row === undefined) {
    return null;
  }
  if (sheet.gone) {
    return <GoneSheet row={row} failure={sheet.failure} onClose={close} focusAfterClose={focusAfterClose} />;
  }
  return (
    <BottomSheet
      open
      title={row.title}
      badge={<Badge kind={row.status.kind}>{row.status.label}</Badge>}
      onClose={close}
      closeDisabled={sheet.pending}
      focusAfterClose={focusAfterClose}
    >
      <p className="text-caption text-muted-foreground">{row.detail}</p>
      {row.errorSummary === "" ? null : (
        <Banner kind="destructive" title="作成に失敗しました。" description={row.errorSummary} />
      )}
      {sheet.failure === null ? null : (
        <Banner kind="destructive" title={sheet.failure.title} description={sheet.failure.description} />
      )}
      {sheet.confirming ? (
        <div className="mt-1.5 flex flex-col gap-2.5">
          <p className="text-body font-bold">この依頼を取り消しますか。</p>
          <p className="text-body text-muted-foreground">{sheet.confirmText}</p>
          <div className="flex gap-2.5">
            <Button ref={focusNode} variant="outline" disabled={sheet.pending} onClick={sheet.keep} className="flex-1">
              やめる
            </Button>
            <Button
              variant="destructive"
              pending={sheet.pending}
              onClick={() => void sheet.cancel()}
              className="flex-1"
            >
              取り消す
            </Button>
          </div>
        </div>
      ) : (
        <div className="mt-1.5 flex flex-col gap-2.5">
          {row.retryable ? (
            <Button pending={sheet.pending} onClick={() => void sheet.retry()} className="w-full">
              もう一度試す
            </Button>
          ) : null}
          {row.cancelable ? (
            <Button
              variant="outline"
              disabled={sheet.pending}
              onClick={sheet.askCancel}
              className="w-full text-destructive"
            >
              依頼を取り消す
            </Button>
          ) : null}
          <Button variant="outline" disabled={sheet.pending} onClick={close} className="w-full">
            閉じる
          </Button>
        </div>
      )}
    </BottomSheet>
  );
}
