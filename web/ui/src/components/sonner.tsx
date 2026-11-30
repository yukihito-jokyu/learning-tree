import type { ToasterProps } from "sonner";
import { Toaster as Sonner } from "sonner";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { TriangleAlertIcon } from "@learning-tree/ui/icons/triangle-alert";
import { cn } from "@learning-tree/ui/lib/utils";

// Toast の土台（shadcn の sonner）。画面からは使わず、晴天の Toast を使う
// 明暗は data-theme の CSS で切り替わるので next-themes は使わない（rules 6 の3）。印は src/icons/ のものにする
export function Toaster({ className, ...props }: ToasterProps) {
  return (
    <Sonner
      className={cn("toaster group", className)}
      icons={{
        success: <CircleCheckIcon className="size-5" />,
        warning: <TriangleAlertIcon className="size-5" />,
        error: <CircleAlertIcon className="size-5" />,
        loading: <LoaderCircleIcon className="size-5 animate-spin" />,
      }}
      {...props}
    />
  );
}
