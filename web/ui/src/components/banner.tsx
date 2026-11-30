import type * as React from "react";
import type { VariantProps } from "class-variance-authority";
import { cva } from "class-variance-authority";
import { Alert, AlertDescription, AlertTitle } from "@learning-tree/ui/components/alert";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";
import { TriangleAlertIcon } from "@learning-tree/ui/icons/triangle-alert";
import { cn } from "@learning-tree/ui/lib/utils";

// 晴天の Banner。種類ごとに -soft の地と同じ色の印。左端に色の線を付けない
export const bannerVariants = cva("gap-3 rounded-lg p-4 text-foreground", {
  variants: {
    kind: {
      success: "bg-success-soft",
      warning: "bg-warning-soft",
      destructive: "bg-destructive-soft",
    },
  },
});

type BannerKind = NonNullable<VariantProps<typeof bannerVariants>["kind"]>;

type BannerProps = {
  kind: BannerKind;
  // 1行目の太字の要点
  title: string;
  // 2行目の次にすること
  description: string;
  className?: string;
};

// 状態を色だけでなく印の形でも分ける
const marks: Record<BannerKind, React.ReactNode> = {
  success: <CircleCheckIcon className="size-5.5 shrink-0 text-success" />,
  warning: <TriangleAlertIcon className="size-5.5 shrink-0 text-warning" />,
  destructive: <CircleAlertIcon className="size-5.5 shrink-0 text-destructive" />,
};

export function Banner({ kind, title, description, className }: BannerProps) {
  return (
    // 要対応だけを読み上げの割り込み（alert）にし、完了と注意は割り込まない知らせ（status）にする
    <Alert role={kind === "destructive" ? "alert" : "status"} className={cn(bannerVariants({ kind }), className)}>
      {marks[kind]}
      <div className="flex flex-col gap-1">
        <AlertTitle className="text-body font-bold">{title}</AlertTitle>
        <AlertDescription className="text-label">{description}</AlertDescription>
      </div>
    </Alert>
  );
}
