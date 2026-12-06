import type * as React from "react";
import { useCallback, useState } from "react";
import { cn } from "@learning-tree/ui/lib/utils";

// 0.3秒以内に終わる読み込みでは見せない（晴天）。待つ間は場所だけを取り、見えなくしておく
const showDelayMs = 300;

// 晴天の Skeleton。明滅は animate-pulse（2秒）のまま。晴天の1.6秒との違いは #109 の D1。
// 0.3秒の待ちは、要素が付いたときに始め、外れたときにやめる。ref はこの待ちに使うので、使う側からは受けない
export function Skeleton({ className, ...props }: Omit<React.ComponentProps<"div">, "ref">) {
  const [visible, setVisible] = useState(false);
  const showLater = useCallback(() => {
    const timer = setTimeout(() => {
      setVisible(true);
    }, showDelayMs);
    return () => {
      clearTimeout(timer);
    };
  }, []);
  return (
    <div
      data-slot="skeleton"
      aria-hidden="true"
      className={cn("animate-pulse rounded-md bg-muted", !visible && "invisible", className)}
      {...props}
      ref={showLater}
    />
  );
}
