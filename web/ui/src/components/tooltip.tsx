import type * as React from "react";
import { useCallback, useRef, useState } from "react";
import { cva } from "class-variance-authority";
import type { VariantProps } from "class-variance-authority";
import { cn } from "@learning-tree/ui/lib/utils";

// 出すまでの待ち（晴天の Tooltip は0.5秒後に出す）
const showDelayMs = 500;

// 開いた一覧（Menu など）を持つボタンでは、一覧が開いている間は出さない
const expandedSelector = '[aria-expanded="true"]';

// 吹き出しの見た目。side は上か下か、align は包んだボタンのどの端にそろえるか。
// ダイアログの右上やカードの右上のように、真ん中にそろえると切れる・はみ出す場所では、使う側が side と align で逃がす
export const tooltipVariants = cva(
  "pointer-events-none absolute z-20 w-max max-w-60 rounded-sm bg-foreground px-2.5 py-1.5 text-caption text-background",
  {
    variants: {
      side: {
        top: "bottom-full mb-1",
        bottom: "top-full mt-1",
      },
      align: {
        start: "left-0",
        center: "left-1/2 -translate-x-1/2",
        end: "right-0",
      },
    },
    defaultVariants: {
      side: "top",
      align: "center",
    },
  },
);

type TooltipProps = VariantProps<typeof tooltipVariants> & {
  // 吹き出しの文。アイコンだけのボタンでは、ボタンの aria-label と同じ文にする
  label: string;
  // 包むボタン1つ（Menu も包める）
  children: React.ReactNode;
  // 包む枠の置き場所（absolute など）を使う側が決める
  className?: string;
};

// 晴天の Tooltip（rules 3.1）。PC のアイコンだけのボタンを包み、マウスを乗せるか、キーボードでフォーカスすると0.5秒後に説明を出す。
// Esc・押す・離れる・フォーカスが外へ出ると消す。shadcn の tooltip は radix-ui などの外の部品が増えるので使わず、包む枠のイベントで作る。
// 読み上げの名前はボタンの aria-label のままにし、吹き出しを aria-describedby で結ばない（同じ文を2回読ませないため）
export function Tooltip({ label, children, side, align, className }: TooltipProps) {
  const [open, setOpen] = useState(false);
  const wrapperRef = useRef<HTMLSpanElement | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  // 枠が外れるときに、待っている出す予定を捨てる
  const attachWrapper = useCallback((wrapper: HTMLSpanElement | null) => {
    wrapperRef.current = wrapper;
    return () => {
      clearTimeout(timer.current);
    };
  }, []);

  const show = () => {
    clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      if (wrapperRef.current?.querySelector(expandedSelector) === null) {
        setOpen(true);
      }
    }, showDelayMs);
  };

  const hide = () => {
    clearTimeout(timer.current);
    setOpen(false);
  };

  return (
    // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- 枠は押せるものではなく、包んだボタンから泡立つ pointer・focus・keydown を受けて吹き出しを出し消しするだけ。role を付けると読み上げに要らない区切りが増える
    <span
      ref={attachWrapper}
      data-slot="tooltip"
      className={cn("relative inline-flex", className)}
      onPointerEnter={(event) => {
        if (event.pointerType !== "touch") {
          show();
        }
      }}
      onPointerLeave={hide}
      // 押したら消し、離れて乗せ直すまで出さない
      onPointerDown={hide}
      onFocus={(event) => {
        // キーボードで移ったフォーカスだけで出す。開いた一覧の中へ移ったときは消す
        if (event.currentTarget.querySelector(expandedSelector) !== null) {
          hide();
        } else if (event.target.matches(":focus-visible")) {
          show();
        }
      }}
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) {
          hide();
        }
      }}
      onKeyDown={(event) => {
        // 吹き出しが出ていれば、それだけを消す（周りの dialog が Esc で閉じないよう、既定の動きを止める）
        if (event.key === "Escape") {
          if (open) {
            event.preventDefault();
          }
          hide();
        }
      }}
    >
      {children}
      {open ? (
        <span role="tooltip" className={tooltipVariants({ side, align })}>
          {label}
        </span>
      ) : null}
    </span>
  );
}
