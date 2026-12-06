import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { TextArea } from "@learning-tree/ui/components/text-area";
import type { QueueInstructionEditOptions } from "./use-queue-instruction-edit";
import { useQueueInstructionEdit } from "./use-queue-instruction-edit";

// 待ちの依頼の「指示文を直す」のボタンとモーダル。並びはデザインの Queue.dc.html の右の枠のボタンと、
// 「指示文を直す」のモーダル（説明・「AIへの指示文」の欄・テンプレートは変わらないことの注記・やめると保存する）。
// モーダルは外側を押しても閉じない（Esc と「やめる」で閉じる）。判断は use-queue-instruction-edit.ts
export function QueueInstructionEdit({ request }: QueueInstructionEditOptions) {
  const {
    editable,
    open,
    dialogOpen,
    text,
    changeText,
    textRef,
    fieldError,
    error,
    submit,
    close,
    pending,
    closedError,
    bannerRef,
  } = useQueueInstructionEdit({ request });
  return (
    <>
      {editable ? (
        <Button variant="outline" onClick={open}>
          指示文を直す
        </Button>
      ) : null}
      {closedError === null ? null : (
        // 直している間に待ちでなくなって閉じたときの、フォーカスの行き先。Tab では止まらない
        <div
          ref={bannerRef}
          tabIndex={-1}
          className="rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <Banner kind="destructive" title={closedError.title} description={closedError.description} />
        </div>
      )}
      {dialogOpen ? (
        <FormDialog
          open
          title="指示文を直す"
          description="作り始める前なら、指示文を直せます。"
          closeDisabled={pending}
          onClose={close}
          className="max-w-150"
        >
          <form
            noValidate
            onSubmit={(event) => {
              event.preventDefault();
              void submit();
            }}
            className="flex flex-col gap-5"
          >
            {error === null ? null : <Banner kind="destructive" title={error.title} description={error.description} />}
            <div className="flex flex-col gap-2">
              <TextArea
                ref={textRef}
                label="AIへの指示文"
                value={text}
                error={fieldError}
                onChange={(event) => {
                  changeText(event.target.value);
                }}
              />
              <span className="text-caption text-muted-foreground">
                テンプレートから作った文です。ここで直しても、テンプレートは変わりません。
              </span>
            </div>
            <div className="flex justify-end gap-3">
              <Button variant="outline" disabled={pending} onClick={close}>
                やめる
              </Button>
              <Button type="submit" pending={pending}>
                保存する
              </Button>
            </div>
          </form>
        </FormDialog>
      ) : null}
    </>
  );
}
