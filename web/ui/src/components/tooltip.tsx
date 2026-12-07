import type * as React from "react";
import { useCallback, useRef, useState } from "react";
import { cva } from "class-variance-authority";
import type { VariantProps } from "class-variance-authority";
import { showInTopLayer, watchViewportMove } from "@learning-tree/ui/lib/top-layer";
import { cn } from "@learning-tree/ui/lib/utils";

// 出すまでの待ち（晴天の Tooltip は0.5秒後に出す）
const showDelayMs = 500;

// 開いた一覧（Menu など）を持つボタンでは、一覧が開いている間は出さない
const expandedSelector = '[aria-expanded="true"]';

// 包んだボタンのどの端にそろえるか。真ん中にそろえると窓の端で切れる場所では、使う側が start か end で逃がす
type TooltipAlign = "start" | "center" | "end";

// 真ん中を求めるときに割る数
const sides = 2;

// 吹き出しの見た目。popover で最上層に出し、置き場所は出したときに包む枠の位置から決める（placeBubble）。
// side は上か下かで、包む枠との間（1）を、上なら上へ、下なら下へ空ける
export const tooltipVariants = cva(
  "pointer-events-none fixed inset-auto z-20 m-0 w-max max-w-60 rounded-sm bg-foreground px-2.5 py-1.5 text-caption text-background",
  {
    variants: {
      side: {
        top: "-mt-1",
        bottom: "mt-1",
      },
    },
    defaultVariants: {
      side: "top",
    },
  },
);

// 吹き出しを最上層に出し、包む枠の side（上か下）に align の端をそろえて置く。窓の右と左の端からはみ出さないよう寄せ、
// 置いた側の窓の端（下に置いて下の端、上に置いて上の端）に入りきらなければ反対の側に置く。
// 包む枠との間は side の余白（mt-1・-mt-1）で空けるので、反対に置くときは置いた位置と包む枠の差から間を測る（Menu の一覧と同じ）
function placeBubble(bubble: HTMLElement, wrapper: HTMLElement, side: "top" | "bottom", align: TooltipAlign) {
  showInTopLayer(bubble);
  const box = wrapper.getBoundingClientRect();
  const width = bubble.offsetWidth;
  const height = bubble.offsetHeight;
  const lefts: Record<TooltipAlign, number> = {
    start: box.left,
    center: box.left + (box.width - width) / sides,
    end: box.right - width,
  };
  const left = Math.max(Math.min(lefts[align], window.innerWidth - width), 0);
  bubble.style.setProperty("left", `${left}px`);
  bubble.style.setProperty("top", `${side === "bottom" ? box.bottom : box.top - height}px`);
  const placed = bubble.getBoundingClientRect();
  if (side === "bottom" && placed.bottom > window.innerHeight) {
    const gap = placed.top - box.bottom;
    bubble.style.setProperty("top", `${Math.max(box.top - height - gap - gap, 0)}px`);
  } else if (side === "top" && placed.top < 0) {
    const gap = box.top - placed.bottom;
    bubble.style.setProperty("top", `${box.bottom + gap + gap}px`);
  }
}

type TooltipProps = VariantProps<typeof tooltipVariants> & {
  // 包んだボタンのどの端に吹き出しをそろえるか（既定は真ん中）
  align?: TooltipAlign;
  // 吹き出しの文。アイコンだけのボタンでは、ボタンの aria-label と同じ文にする
  label: string;
  // 包むボタン1つ（Menu も包める）
  children: React.ReactNode;
  // 包む枠の置き場所（absolute など）を使う側が決める
  className?: string;
};

// 晴天の Tooltip（rules 3.1）。PC のアイコンだけのボタンを包み、マウスを乗せるか、キーボードでフォーカスすると0.5秒後に説明を出す。
// Esc・押す・離れる・フォーカスが外へ出る・画面を送る・窓の大きさが変わると消す。Esc は、出ている間はフォーカスがどこにあっても受ける（マウスで出したときはフォーカスが外にあるため）。
// shadcn の tooltip は radix-ui などの外の部品が増えるので使わず、包む枠のイベントで作る。
// 吹き出しの文はボタンの aria-label の写しなので、aria-hidden で読み上げから隠す（読み進めで同じ文を2回読ませないため）
// 吹き出しは Menu の一覧と同じく popover で最上層に出し、置く面（帯のマップの foreignObject など）の大きさや overflow で切れないようにする
// （人が決めた（2026-12-07、PR #211））
export function Tooltip({ label, children, side, align = "center", className }: TooltipProps) {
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

  // 吹き出しは出ている間だけ描くので、付いたときに置き、外れるときの片付けで見張りを外す。
  // 出ている間だけ、文書で Esc を受けて消す。
  // Esc が枠の中（キーボードのフォーカスで出したボタン）から来たときだけ、周りの dialog が一緒に閉じないよう既定の動きを止める。
  // 外から来た Esc（マウスで出したまま検索欄で押したときなど）は、消すだけで本来の行き先（検索欄の文字を消す・dialog を閉じる）にも届ける。
  // 置いた後に画面か置く面が動くと包む枠から離れるので、送り（scroll）と窓の大きさの変化でも消す
  const attachBubble = useCallback(
    (bubble: HTMLSpanElement | null) => {
      // 片付けを返すので、React 19 は外れるときに null では呼ばない
      const doc = bubble?.ownerDocument;
      if (bubble !== null && wrapperRef.current !== null) {
        placeBubble(bubble, wrapperRef.current, side ?? "top", align);
      }
      const closeOnEscape = (event: KeyboardEvent) => {
        if (event.key === "Escape") {
          if (event.target instanceof Node && wrapperRef.current?.contains(event.target) === true) {
            event.preventDefault();
          }
          clearTimeout(timer.current);
          setOpen(false);
        }
      };
      doc?.addEventListener("keydown", closeOnEscape);
      const unwatch = watchViewportMove(() => {
        clearTimeout(timer.current);
        setOpen(false);
      });
      return () => {
        doc?.removeEventListener("keydown", closeOnEscape);
        unwatch();
      };
    },
    [side, align],
  );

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
    // 枠は押せるものではなく、包んだボタンから泡立つイベントを受けるだけなので、意味を持たない presentation にする
    <span
      ref={attachWrapper}
      role="presentation"
      data-slot="tooltip"
      className={cn("inline-flex", className)}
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
        // 出す前の待ちを Esc で捨てる。出ているときは attachBubble が消す
        if (event.key === "Escape") {
          clearTimeout(timer.current);
        }
      }}
    >
      {children}
      {open ? (
        <span ref={attachBubble} aria-hidden="true" data-slot="tooltip-content" className={tooltipVariants({ side })}>
          {label}
        </span>
      ) : null}
    </span>
  );
}
