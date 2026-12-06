import type * as React from "react";
import type { VariantProps } from "class-variance-authority";
import { cva } from "class-variance-authority";
import { cn } from "@learning-tree/ui/lib/utils";

// 晴天の Badge（rules 3.1）。shadcn の badge は asChild のために radix-ui を増やすので、span だけで作る。押せる見た目にしない
export const badgeVariants = cva(
  "inline-flex h-6 shrink-0 items-center gap-1 rounded-[6px] px-2 text-xs font-bold whitespace-nowrap [&_svg]:size-3.5 [&_svg]:shrink-0",
  {
    variants: {
      kind: {
        // 通常
        default: "bg-muted text-link",
        // 完了
        success: "bg-success-soft text-success",
        // 注意
        warning: "bg-warning-soft text-warning",
        // 要対応
        destructive: "bg-destructive-soft text-destructive",
      },
    },
    defaultVariants: {
      kind: "default",
    },
  },
);

type BadgeProps = React.ComponentProps<"span"> & VariantProps<typeof badgeVariants>;

export function Badge({ className, kind, ...props }: BadgeProps) {
  return <span data-slot="badge" className={cn(badgeVariants({ kind: kind ?? "default" }), className)} {...props} />;
}
