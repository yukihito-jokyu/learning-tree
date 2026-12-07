import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { Dialog } from "@learning-tree/ui/components/dialog";
import type { CancelNotice, QueueCancelOptions } from "./use-queue-cancel";
import { cancelNoticeId, useQueueCancel } from "./use-queue-cancel";

// 依頼の「依頼を取り消す」のボタンと確かめ（デザインの Queue.dc.html の右の枠のいちばん下と、取り消しの確認）。
// 確かめは元に戻せない操作の Dialog で、最初に「やめる」へフォーカスが移り、外側を押しても閉じない。判断は use-queue-cancel.ts
export function QueueCancel({ request, title, notice }: QueueCancelOptions) {
  const {
    cancelable,
    open,
    dialogOpen,
    close,
    confirm,
    pending,
    title: dialogTitle,
    body,
    error,
    focusFirstButton,
  } = useQueueCancel({ request, title, notice });
  return (
    <>
      {cancelable ? (
        <Button variant="outline" className="w-full text-destructive" onClick={open}>
          依頼を取り消す
        </Button>
      ) : null}
      <Dialog
        open={dialogOpen}
        title={dialogTitle}
        confirmLabel="取り消す"
        confirmVariant="destructive"
        pending={pending}
        onConfirm={() => {
          void confirm();
        }}
        onCancel={close}
      >
        <div className="flex flex-col gap-3">
          {error === null ? null : (
            <div ref={focusFirstButton}>
              <Banner kind="destructive" title={error.title} description={error.description} />
            </div>
          )}
          <p>{body}</p>
        </div>
      </Dialog>
    </>
  );
}

// 取り消せずに閉じたときの誤り（「状態が変わりました」）。作成キューの中身の上に出し、フォーカスの行き先にする。Tab では止まらない
export function QueueCancelNotice({ notice }: { notice: CancelNotice }) {
  if (notice.notice === null) {
    return null;
  }
  return (
    <div
      id={cancelNoticeId}
      tabIndex={-1}
      className="rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <Banner kind="destructive" title={notice.notice.title} description={notice.notice.description} />
    </div>
  );
}
