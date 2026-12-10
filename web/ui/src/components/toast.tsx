import type { CSSProperties } from "react";
import { toast } from "sonner";
import { Toaster } from "@learning-tree/ui/components/sonner";

// 晴天の Toast。操作なしは4秒、操作付きは6秒で消える。PC は下の中央（スマホの TabBar の上は、スマホの画面の issue で足す）
const toastMs = 4000;
const toastWithActionMs = 6000;
// 幅はデザインの 480px。sonner は幅を自分の CSS 変数で決めるので、Tailwind のクラスではなく変数で渡す
const toasterStyle: CSSProperties & Record<"--width", string> = { "--width": "480px" };
// 右端の文のボタン。操作が無いときは「閉じる」、あるときは操作（「元に戻す」など）を同じ形で出す。
// 本文と1行の flex に並ぶので、本文が長いときは本文を折り返し、ボタンは縮めず1行のまま残す
const toastButtonClass =
  "ml-auto min-h-11 shrink-0 rounded-sm whitespace-nowrap px-3 text-label text-background underline underline-offset-4 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-foreground";

// 画面の外枠に1つだけ置く。
// sonner の CSS は層の外にあり、z-index を Tailwind の層の中の z-50 より強く付けるので、重要度の印（!）で z-50 にそろえる
export function Toast() {
  return (
    <Toaster
      position="bottom-center"
      className="z-50!"
      style={toasterStyle}
      toastOptions={{
        unstyled: true,
        classNames: {
          toast:
            "flex min-h-14 w-full items-center gap-3 rounded-lg bg-foreground py-2 pr-2 pl-4 font-sans text-label text-background shadow-card",
          icon: "text-toast-mark",
          actionButton: toastButtonClass,
          cancelButton: toastButtonClass,
        },
      }}
    />
  );
}

type ShowToastInput = {
  // 文は「<動詞の過去の形>」（「保存しました」など）
  message: string;
  // 元に戻せる操作の「元に戻す」など
  action?: { label: string; onClick: () => void };
};

// 完了を知らせる。失敗は Toast で済ませず、Banner か FieldError で出す
export function showToast({ message, action }: ShowToastInput): void {
  toast.success(message, {
    duration: action === undefined ? toastMs : toastWithActionMs,
    action,
    cancel:
      action === undefined
        ? {
            label: "閉じる",
            onClick: () => {
              // sonner の cancel は押すと消える。消える以外にすることは無い
            },
          }
        : undefined,
  });
}
