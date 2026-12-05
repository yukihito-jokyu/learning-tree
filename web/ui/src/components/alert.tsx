import type * as React from "react";
import { cn } from "@learning-tree/ui/lib/utils";

// Banner の土台（shadcn の alert）。画面からは使わず、晴天の Banner を使う
// 見た目の種類は Banner が持つので、ここは印と文を横に並べる枠だけにする

export function Alert({ className, ...props }: React.ComponentProps<"div">) {
  return <div data-slot="alert" role="alert" className={cn("flex w-full items-start", className)} {...props} />;
}

export function AlertTitle({ className, ...props }: React.ComponentProps<"div">) {
  return <div data-slot="alert-title" className={className} {...props} />;
}

export function AlertDescription({ className, ...props }: React.ComponentProps<"div">) {
  return <div data-slot="alert-description" className={className} {...props} />;
}
