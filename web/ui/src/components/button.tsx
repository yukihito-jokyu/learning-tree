import type * as React from "react";
import type { VariantProps } from "class-variance-authority";
import { cva } from "class-variance-authority";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { cn } from "@learning-tree/ui/lib/utils";

// 晴天の Button（rules 3.2）。主・控えめ・取り消しの3種類だけを持つ
// 枠の色は種類ごとに1つだけ書く。画面で Link に buttonVariants を付けると cn を通らず、色が2つ残ると CSS の並びで透明が勝って枠線が消えるため
export const buttonVariants = cva(
  "inline-flex h-12 shrink-0 items-center justify-center gap-2 rounded-md border px-5 text-button whitespace-nowrap transition duration-120 ease-standard outline-none select-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        // 主。1画面に1つ
        default:
          "border-transparent bg-primary text-primary-foreground shadow-press active:translate-y-0.75 active:shadow-none",
        // 控えめ
        outline: "border-border bg-secondary text-foreground hover:bg-accent",
        // 取り消し
        destructive: "border-transparent bg-destructive text-destructive-foreground",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  },
);

// asChild（別の要素として出す仕組み）は持たない。リンクの見た目のボタンが要る issue で作る（#109 q12）
type ButtonProps = React.ComponentProps<"button"> &
  VariantProps<typeof buttonVariants> & {
    // 送っている間。押せなくし、文の前に回転の印を出す
    pending?: boolean;
  };

export function Button({
  className,
  variant,
  pending = false,
  type = "button",
  disabled,
  children,
  ...props
}: ButtonProps) {
  // variant に null が来ても主にする（cva の既定は undefined のときしか効かない）
  const kind = variant ?? "default";
  return (
    <button
      // type は既定を button にする。フォームの送信に使うときは type="submit" を渡す
      // oxlint-disable-next-line react/button-has-type -- 既定を button にした props の type をそのまま渡すため、値が式になる
      type={type}
      data-slot="button"
      data-variant={kind}
      className={cn(buttonVariants({ variant: kind }), className)}
      disabled={pending || disabled}
      aria-busy={pending ? true : undefined}
      {...props}
    >
      {pending ? <LoaderCircleIcon className="size-5 animate-spin" /> : null}
      {children}
    </button>
  );
}
