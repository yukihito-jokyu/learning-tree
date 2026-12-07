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

// 取り消せずに閉じたときと、もう一度試せなかったときの誤り（「状態が変わりました」）。作成キューの中身の上に出し、フォーカスの行き先にする。Tab では止まらない。
// 晴天の Banner に閉じる形が無いので、右端に「閉じる」の控えめなボタンを重ねる（Toast の「閉じる」と同じ言葉）
export function QueueCancelNotice({ notice }: { notice: CancelNotice }) {
  if (notice.notice === null) {
    return null;
  }
  return (
    <div
      id={cancelNoticeId}
      tabIndex={-1}
      className="relative rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <Banner
        kind="destructive"
        title={notice.notice.title}
        description={notice.notice.description}
        className="pr-32"
      />
      <Button variant="outline" className="absolute top-1/2 right-4 -translate-y-1/2" onClick={notice.dismiss}>
        閉じる
      </Button>
    </div>
  );
}
