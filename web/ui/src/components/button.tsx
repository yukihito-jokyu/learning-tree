import type * as React from "react";
import type { VariantProps } from "class-variance-authority";
import { cva } from "class-variance-authority";
import { Slot } from "radix-ui";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { cn } from "@learning-tree/ui/lib/utils";

// 晴天の Button（rules 3.2）。主・控えめ・取り消しの3種類だけを持つ
export const buttonVariants = cva(
  "inline-flex h-12 shrink-0 items-center justify-center gap-2 rounded-md border border-transparent px-5 text-button whitespace-nowrap transition duration-120 ease-standard outline-none select-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        // 主。1画面に1つ
        default: "bg-primary text-primary-foreground shadow-press active:translate-y-0.75 active:shadow-none",
        // 控えめ
        outline: "border-border bg-secondary text-foreground hover:bg-accent",
        // 取り消し
        destructive: "bg-destructive text-destructive-foreground",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  },
);

type ButtonProps = React.ComponentProps<"button"> &
  VariantProps<typeof buttonVariants> & {
    asChild?: boolean;
    // 送っている間。押せなくし、文の前に回転の印を出す（asChild のときは印を出さない）
    pending?: boolean;
  };

type ButtonSlotProps = Omit<ButtonProps, "asChild" | "type"> & { classes: string };

// asChild のとき。a などの子は disabled を持たないので、押せない見た目・aria-disabled・フォーカスを外すことで示す
function ButtonSlot({ classes, variant, pending, disabled, children, ...props }: ButtonSlotProps) {
  const blocked = pending === true || disabled === true;
  return (
    <Slot.Root
      data-slot="button"
      data-variant={variant ?? "default"}
      className={cn(classes, blocked && "pointer-events-none opacity-50")}
      aria-disabled={blocked ? true : undefined}
      aria-busy={pending === true ? true : undefined}
      tabIndex={blocked ? -1 : undefined}
      {...props}
    >
      {children}
    </Slot.Root>
  );
}

export function Button({
  className,
  variant,
  asChild = false,
  pending = false,
  type = "button",
  disabled,
  children,
  ...props
}: ButtonProps) {
  // variant に null が来ても主にする（cva の既定は undefined のときしか効かない）
  const kind = variant ?? "default";
  const classes = cn(buttonVariants({ variant: kind }), className);
  if (asChild) {
    return (
      <ButtonSlot classes={classes} variant={kind} pending={pending} disabled={disabled} {...props}>
        {children}
      </ButtonSlot>
    );
  }
  return (
    <button
      // type は既定を button にする。フォームの送信に使うときは type="submit" を渡す
      // oxlint-disable-next-line react/button-has-type -- 既定を button にした props の type をそのまま渡すため、値が式になる
      type={type}
      data-slot="button"
      data-variant={kind}
      className={classes}
      disabled={pending || disabled}
      aria-busy={pending ? true : undefined}
      {...props}
    >
      {pending ? <LoaderCircleIcon className="size-5 animate-spin" /> : null}
      {children}
    </button>
  );
}
