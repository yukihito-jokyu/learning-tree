import { useEffect, useId, useRef } from "react";
import type { ReactNode } from "react";
import { Button } from "@learning-tree/ui/components/button";

type DialogProps = {
  open: boolean;
  title: string;
  // 題の下の本文。確かめてほしいこと（消えるもの・元に戻せないこと）を書く
  children: ReactNode;
  // 右の実行のボタンの文。動詞で短く（「削除する」など）
  confirmLabel: string;
  // 取り消せない操作は destructive にする
  confirmVariant?: "default" | "destructive";
  // 実行している間。両方のボタンを押せなくし、Esc でも閉じない
  pending?: boolean;
  // 本数を読んでいる間など、まだ実行できないとき
  confirmDisabled?: boolean;
  onConfirm: () => void;
  // 「やめる」と Esc で呼ぶ。閉じるかどうかは使う側が open で決める
  onCancel: () => void;
};

// 晴天の Dialog（rules 3.1）。HTML の dialog を showModal で開き、背後を scrim で覆ってほかの場所を押せなくする。
// 開くと最初のボタン（やめる）にフォーカスが移り、閉じるとブラウザが開く前の場所へフォーカスを戻す
export function Dialog({
  open,
  title,
  children,
  confirmLabel,
  confirmVariant = "default",
  pending = false,
  confirmDisabled = false,
  onConfirm,
  onCancel,
}: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();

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

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      onCancel={(event) => {
        // Esc で閉じるのはブラウザに任せず、使う側の open に合わせる
        event.preventDefault();
        if (!pending) {
          onCancel();
        }
      }}
      className="z-40 m-auto w-full max-w-90 rounded-2xl bg-card p-6 text-foreground shadow-card backdrop:bg-scrim dark:shadow-none"
    >
      <div className="flex flex-col gap-4">
        <h2 id={titleId} className="text-heading">
          {title}
        </h2>
        <div className="text-body">{children}</div>
        <div className="flex justify-end gap-3">
          <Button variant="outline" disabled={pending} onClick={onCancel}>
            やめる
          </Button>
          <Button variant={confirmVariant} pending={pending} disabled={confirmDisabled} onClick={onConfirm}>
            {confirmLabel}
          </Button>
        </div>
      </div>
    </dialog>
  );
}
