import { useEffect, useId, useLayoutEffect, useRef } from "react";
import type { ReactNode } from "react";
import { Button } from "@learning-tree/ui/components/button";

type DialogProps = {
  open: boolean;
  title: string;
  // 題の下の本文。確かめてほしいこと（消えるもの・元に戻せないこと）を書く
  children: ReactNode;
  // 右の実行のボタンの文。動詞で短く（「削除する」など）
  confirmLabel: string;
  // 左の取りやめのボタンの文。既定は晴天の「やめる」。取りやめると何が続くかを示したいとき（「このまま残る」など）に替える
  cancelLabel?: string;
  // 取り消せない操作は destructive にする
  confirmVariant?: "default" | "destructive";
  // 実行している間。両方のボタンを押せなくし、Esc でも閉じない
  pending?: boolean;
  // 本数を読んでいる間など、まだ実行できないとき
  confirmDisabled?: boolean;
  onConfirm: () => void;
  // 取りやめのボタンと Esc で呼ぶ。閉じるかどうかは使う側が open で決める
  onCancel: () => void;
};

// 晴天の Dialog（rules 3.1）。HTML の dialog を showModal で開き、背後を scrim で覆ってほかの場所を押せなくする。
// 開くと最初のボタン（やめる）にフォーカスが移り、閉じる（open を false にする・外す）とブラウザが開く前の場所へフォーカスを戻す。
// 開く前の場所が閉じるときに無くなっていたら（削除した行のボタンなど）、行き先は使う側が決めてフォーカスを移す
export function Dialog({
  open,
  title,
  children,
  confirmLabel,
  cancelLabel = "やめる",
  confirmVariant = "default",
  pending = false,
  confirmDisabled = false,
  onConfirm,
  onCancel,
}: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const bodyId = useId();

  useEffect(() => {
    const dialog = ref.current;
    if (dialog === null) {
      return;
    }
    if (open && !dialog.open) {
      dialog.showModal();
    } else if (!open && dialog.open) {
      dialog.close();
    }
  }, [open]);

  // 開いたまま外されるときも、DOM から外れる前に close を通す。ブラウザが開く前の場所へフォーカスを戻すのは
  // close の手順の中だけで、開いた dialog を DOM から外してもフォーカスは戻らず body へ落ちるため。
  // 外すときの layout effect の片付けは、DOM から外す前に走る
  useLayoutEffect(() => {
    const dialog = ref.current;
    return () => {
      if (dialog?.open === true) {
        dialog.close();
      }
    };
  }, []);

  return (
    <dialog
      ref={ref}
      // 元に戻せない操作の確かめだけに使うので alertdialog にし、本文を説明として読ませる
      role="alertdialog"
      aria-labelledby={titleId}
      aria-describedby={bodyId}
      onCancel={(event) => {
        // Esc で閉じるのはブラウザに任せず、使う側の open に合わせる
        event.preventDefault();
        if (!pending) {
          onCancel();
        }
      }}
      className="z-40 m-auto w-full max-w-110 rounded-2xl bg-card p-6 text-foreground shadow-card backdrop:bg-scrim dark:shadow-none"
    >
      <div className="flex flex-col gap-2">
        <h2 id={titleId} className="text-heading">
          {title}
        </h2>
        <div id={bodyId} className="text-body text-muted-foreground">
          {children}
        </div>
        <div className="mt-3 flex justify-end gap-3">
          <Button variant="outline" disabled={pending} onClick={onCancel}>
            {cancelLabel}
          </Button>
          <Button variant={confirmVariant} pending={pending} disabled={confirmDisabled} onClick={onConfirm}>
            {confirmLabel}
          </Button>
        </div>
      </div>
    </dialog>
  );
}
