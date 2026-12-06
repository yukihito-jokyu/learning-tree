import { useId } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { TextArea } from "@learning-tree/ui/components/text-area";
import type { QueueInstructionEditOptions } from "./use-queue-instruction-edit";
import { emptyNoteText, useQueueInstructionEdit } from "./use-queue-instruction-edit";

// 待ちの依頼の「指示文を直す」のボタンとモーダル。右の枠の下の操作の区画で「ログを見る」と同じ行に並ぶ（flex-wrap の行）。
// 閉じたときの誤りは、ボタンの行の下に回して全幅で出す。並びはデザインの Queue.dc.html の右の枠のボタンと、
// 「指示文を直す」のモーダル（説明・「AIへの指示文」の欄・テンプレートは変わらないことの注記・やめると保存する）。
// 欄が空のときは「保存する」を押せなくし、押せない理由の文を aria-describedby で結ぶ（テンプレートの編集と同じ形）。
// モーダルは外側を押しても閉じない（Esc と「やめる」で閉じる）。判断は use-queue-instruction-edit.ts
export function QueueInstructionEdit({ request }: QueueInstructionEditOptions) {
  const reloadedHeadingId = useId();
  const {
    editable,
    open,
    dialogOpen,
    text,
    changeText,
    textRef,
    fieldError,
    error,
    reloaded,
    empty,
    emptyNoteId,
    saveButtonRef,
    submit,
    close,
    saving,
    closedError,
    bannerRef,
  } = useQueueInstructionEdit({ request });
  return (
    <>
      {editable ? (
        <Button variant="outline" className="flex-1" onClick={open}>
          指示文を直す
        </Button>
      ) : null}
      {closedError === null ? null : (
        // 直している間に待ちでなくなって閉じたときの、フォーカスの行き先。Tab では止まらない
        <div
          ref={bannerRef}
          tabIndex={-1}
          className="order-last basis-full rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <Banner kind="destructive" title={closedError.title} description={closedError.description} />
        </div>
      )}
      {dialogOpen ? (
        <FormDialog
          open
          title="指示文を直す"
          description="作り始める前なら、指示文を直せます。"
          closeDisabled={saving}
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
            {reloaded === null ? null : (
              <div className="flex flex-col gap-1.5">
                <h3 id={reloadedHeadingId} className="text-caption font-bold">
                  別の画面で直された指示文
                </h3>
                {/* 長い文でも Banner と見出しを押し出さないよう高さを抑えて中で送る。キーボードでも送れるようフォーカスできる */}
                <section
                  aria-labelledby={reloadedHeadingId}
                  // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- 高さを抑えて中で送る枠。WKWebView はスクロールする要素を自動で Tab の止まり先にしないので、キーボードで止まり矢印で送れるようにする（app-shell の main と同じ）
                  tabIndex={0}
                  className="max-h-24 overflow-y-auto rounded-lg border border-border bg-background p-3 text-caption whitespace-pre-wrap outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  {reloaded}
                </section>
              </div>
            )}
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
            <div className="flex items-center justify-end gap-3">
              {empty ? (
                <span id={emptyNoteId} className="text-caption text-muted-foreground">
                  {emptyNoteText}
                </span>
              ) : null}
              <Button variant="outline" disabled={saving} onClick={close}>
                やめる
              </Button>
              <Button
                ref={saveButtonRef}
                type="submit"
                pending={saving}
                disabled={empty}
                aria-describedby={empty ? emptyNoteId : undefined}
              >
                保存する
              </Button>
            </div>
          </form>
        </FormDialog>
      ) : null}
    </>
  );
}
