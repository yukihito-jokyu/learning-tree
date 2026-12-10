import type { ReactNode, RefObject } from "react";
import { useCallback, useId } from "react";

type BottomSheetProps = {
  open: boolean;
  // 題。dialog の名前にする
  title: string;
  // 題の上に置く状態（Badge など）。無ければ出さない
  badge?: ReactNode;
  // 題の下の中身（補足・Banner・ボタンなど）
  children: ReactNode;
  // Esc で呼ぶ。閉じるかどうかは使う側が open で決める
  onClose: () => void;
  // 送っている間など。Esc でも閉じない
  closeDisabled?: boolean;
  // 閉じたときに、開く前の場所が無くなっていたら（取り消して消えた行など）フォーカスを移す先。web/ui の dialog.tsx の注記の
  // 「行き先は使う側が決める」を、閉じた後に部品の中で行えるようにした（人が決めた（2026-12-10、寝る前に推奨どおりと答えた））
  focusAfterClose?: RefObject<HTMLElement | null>;
};

// 晴天の BottomSheet（rules 3.1）。スマホで、選んだものの中身と操作を下から出す。Dialog・FormDialog と同じく HTML の dialog を
// showModal で開き、背後を覆ってほかの場所を押せなくし、Tab を中に閉じ込め、閉じるとブラウザが開く前の場所へフォーカスを戻す。
// 閉じる操作（「閉じる」のボタンなど）は使う側が中身に置く。覆いを押して閉じる形は、dialog に押す操作を付けると
// 読み上げで操作できない要素の押す操作になるので作らない
export function BottomSheet({
  open,
  title,
  badge,
  children,
  onClose,
  closeDisabled = false,
  focusAfterClose,
}: BottomSheetProps) {
  const titleId = useId();

  // open が替わるたびに付け直す。片付けは、open が替わるときと、開いたまま外されるときに DOM から外れる前に走り、
  // close を通して開く前の場所へフォーカスを戻す（FormDialog と同じ）
  const sheetRef = useCallback(
    (dialog: HTMLDialogElement | null) => {
      if (open && dialog !== null && !dialog.open) {
        dialog.showModal();
      }
      return () => {
        if (dialog?.open === true) {
          dialog.close();
          // 開く前の場所が無くなっていると、ブラウザはフォーカスを body に落とす。外す途中の枠の中に残ることもある
          const active = document.activeElement;
          if (active === null || active === document.body || dialog.contains(active)) {
            focusAfterClose?.current?.focus();
          }
        }
      };
    },
    [open, focusAfterClose],
  );

  return (
    <dialog
      ref={sheetRef}
      aria-labelledby={titleId}
      onCancel={(event) => {
        // Esc で閉じるのはブラウザに任せず、使う側の open に合わせる
        event.preventDefault();
        if (!closeDisabled) {
          onClose();
        }
      }}
      onClose={(event) => {
        // Chromium は、間に操作の無い2回目の Esc の cancel を取り消せない形で送り、dialog を閉じてしまう（FormDialog と同じ）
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
      className="z-40 mx-0 mt-auto mb-0 max-h-[85dvh] w-full max-w-none rounded-t-2xl bg-card p-0 text-foreground backdrop:bg-scrim"
    >
      <div className="flex flex-col gap-2.5 px-5 pt-3 pb-7">
        <span data-slot="bottom-sheet-handle" aria-hidden="true" className="mx-auto h-1 w-10 rounded-sm bg-border" />
        {badge === undefined ? null : <span className="self-start">{badge}</span>}
        <h2 id={titleId} className="text-heading">
          {title}
        </h2>
        {children}
      </div>
    </dialog>
  );
}
