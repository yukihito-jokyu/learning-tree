import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import type { QueueAgentSwitchOptions } from "./use-queue-agent-switch";
import { disconnectedNoteText, unchangedNoteText, useQueueAgentSwitch } from "./use-queue-agent-switch";

// 待ちの依頼の「AIを変える」のボタンとモーダル。デザインの Queue.dc.html にはこの操作が無いので、
// 同じ右の枠の「指示文を直す」のボタンとモーダル（説明・欄・注記・やめると保存する）の形にそろえた。
// 欄は、選択肢が2つなので SegmentedControl にする（rules 3.1）。前の Radio の legend と同じく上に「作成のAI」と見せ、読み上げの名前は
// SegmentedControl の legend に任せる。選択肢には、それぞれのつながりの状態を名前の下に添える。今と同じ AI のときは「保存する」を押せなくし、押せない理由の文を aria-describedby で結ぶ。
// モーダルは外側を押しても閉じない（Esc と「やめる」で閉じる）。判断は use-queue-agent-switch.ts
export function QueueAgentSwitch({ request }: QueueAgentSwitchOptions) {
  const {
    switchable,
    open,
    dialogOpen,
    options,
    choice,
    choose,
    choiceRef,
    choiceDisconnected,
    error,
    unchanged,
    unchangedNoteId,
    saveButtonRef,
    submit,
    close,
    saving,
    closedError,
    bannerRef,
  } = useQueueAgentSwitch({ request });
  return (
    <>
      {switchable ? (
        <Button variant="outline" onClick={open}>
          AIを変える
        </Button>
      ) : null}
      {closedError === null ? null : (
        // 変えている間に待ちでなくなって閉じたときの、フォーカスの行き先。Tab では止まらない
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
          title="作成のAIを変える"
          description="作り始める前なら、この依頼を作るAIを変えられます。"
          closeDisabled={saving}
          onClose={close}
          className="max-w-120"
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
            <div ref={choiceRef} className="flex flex-col gap-2">
              <span aria-hidden="true" className="text-caption font-bold text-foreground">
                作成のAI
              </span>
              <SegmentedControl
                legend="作成のAI"
                name={`agent-${request.id}`}
                options={options}
                value={choice}
                disabled={saving}
                onValueChange={choose}
                className="w-full"
              />
              <span className="text-caption text-muted-foreground">
                {choiceDisconnected ? disconnectedNoteText : "選んだAIが、この依頼の動画を作ります。"}
              </span>
            </div>
            <div className="flex items-center justify-end gap-3">
              {unchanged ? (
                <span id={unchangedNoteId} className="text-caption text-muted-foreground">
                  {unchangedNoteText}
                </span>
              ) : null}
              <Button variant="outline" disabled={saving} onClick={close}>
                やめる
              </Button>
              <Button
                ref={saveButtonRef}
                type="submit"
                pending={saving}
                disabled={unchanged}
                aria-describedby={unchanged ? unchangedNoteId : undefined}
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
