import type { ReactNode } from "react";
import { useCallback, useId } from "react";
import { Tooltip } from "@learning-tree/ui/components/tooltip";
import { XIcon } from "@learning-tree/ui/icons/x";
import { cn } from "@learning-tree/ui/lib/utils";

type FormDialogProps = {
  open: boolean;
  title: string;
  // 題の下の短い説明。無ければ出さない
  description?: string;
  // 欄とボタン。送るボタンと「やめる」は使う側が置く
  children: ReactNode;
  // Esc と右上の「閉じる」で呼ぶ。閉じるかどうかは使う側が open で決める
  onClose: () => void;
  // 送っている間など。Esc でも「閉じる」でも閉じない
  closeDisabled?: boolean;
  // 右上に「閉じる」のアイコンのボタンを出すか
  closeButton?: boolean;
  // 幅（max-w-*）を使う側が決める
  className?: string;
};

// 入力のための Dialog（作る・直すのモーダル）。見た目は晴天の Dialog と同じで、role は dialog にする。
// 晴天の Dialog は元に戻せない操作の確かめ（alertdialog・ボタン2つ・最初のボタンへフォーカス）に決めてあるので、
// 欄を入れるモーダルは別の部品にした。HTML の dialog を showModal で開き、背後を覆ってほかの場所を押せなくし、
// Tab を中に閉じ込め、閉じるとブラウザが開く前の場所へフォーカスを戻す。
// 開いたときのフォーカスは showModal に任せる。中の最初の欄へ移したいときは、欄に autofocus の属性を付ける。
// showModal は dialog の ref のコールバックで呼ぶ。ref のコールバックはすべての effect より先に走るので、中の欄が自分の effect で
// フォーカスを移しても、その後で showModal が最初のボタンへフォーカスを動かさない
export function FormDialog({
  open,
  title,
  description,
  children,
  onClose,
  closeDisabled = false,
  closeButton = false,
  className,
}: FormDialogProps) {
  const titleId = useId();
  const descriptionId = useId();

  // open が替わるたびに付け直す。片付けは、open が替わるときと、開いたまま外されるときに DOM から外れる前に走り、
  // close を通して開く前の場所へフォーカスを戻す（Dialog と同じ）
  const dialogRef = useCallback(
    (dialog: HTMLDialogElement | null) => {
      if (open && dialog !== null && !dialog.open) {
        dialog.showModal();
      }
      return () => {
        if (dialog?.open === true) {
          dialog.close();
        }
      };
    },
    [open],
  );

  return (
    <dialog
      ref={dialogRef}
      aria-labelledby={titleId}
      aria-describedby={description === undefined ? undefined : descriptionId}
      onCancel={(event) => {
        // Esc で閉じるのはブラウザに任せず、使う側の open に合わせる
        event.preventDefault();
        if (!closeDisabled) {
          onClose();
        }
      }}
      onClose={(event) => {
        // Chromium は、間に操作の無い2回目の Esc の cancel を取り消せない形で送り、dialog を閉じてしまう。
        // そのとき open がまだ true なら合わせ直す。送っている間は開き直す。閉じたことにすると、答えが失敗のとき
        // Banner が閉じた dialog の中に出て見えないため。送っていなければ、閉じたことを使う側に伝える
        // close の知らせは後から届く。届いたときにもう開いているなら（StrictMode が ref を付け直して開き直したときなど）何もしない
        const dialog = event.currentTarget;
        if (!open || dialog.open) {
          return;
        }
        if (closeDisabled) {
          dialog.showModal();
        } else {
          onClose();
        }
      }}
      className={cn(
        "z-40 m-auto w-full rounded-2xl bg-card p-6 text-foreground shadow-card backdrop:bg-scrim dark:shadow-none",
        className,
      )}
    >
      <div className="flex flex-col gap-5">
        <div className="flex items-start gap-3">
          <div className="flex min-w-0 flex-1 flex-col gap-1">
            <h2 id={titleId} className="text-heading">
              {title}
            </h2>
            {description === undefined ? null : (
              <p id={descriptionId} className="text-body text-muted-foreground">
                {description}
              </p>
            )}
          </div>
          {closeButton ? (
            // dialog の上は切れるので、吹き出しは下の右端に出す
            <Tooltip label="閉じる" side="bottom" align="end" className="shrink-0">
              <button
                type="button"
                aria-label="閉じる"
                disabled={closeDisabled}
                onClick={onClose}
                className="flex size-11 shrink-0 items-center justify-center rounded-sm text-foreground outline-none transition-colors duration-120 ease-standard hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-card disabled:opacity-50"
              >
                <XIcon className="size-5" />
              </button>
            </Tooltip>
          ) : null}
        </div>
        {children}
      </div>
    </dialog>
  );
}
