import type * as React from "react";
import { ChevIcon } from "@learning-tree/ui/icons/chev";
import { cn } from "@learning-tree/ui/lib/utils";

type ListRowProps = React.ComponentProps<"a"> & {
  // 左のアイコン。無ければ出さない（スマホの動画の一覧の元の動画など）
  icon?: React.ReactNode;
  // 項目名
  label: string;
  // 項目名の下の補足。空か無ければ出さない
  description?: string;
  // 右端の chev の前に置く状態（Badge など）。無ければ出さない
  aside?: React.ReactNode;
};

// 晴天の ListRow（rules 3.3）。一覧の1行で、行き先へのリンクにする
// 画面の住所の道具を知らないように <a> の props をそのまま受ける。pc は TanStack Router の createLink で包む
export function ListRow({ icon, label, description, aside, className, ...props }: ListRowProps) {
  return (
    <a
      data-slot="list-row"
      className={cn(
        "flex min-h-14 items-center gap-3 border-t border-border px-4.5 py-2 text-foreground no-underline transition-colors duration-120 ease-standard outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset active:bg-accent [&_svg]:shrink-0",
        className,
      )}
      {...props}
    >
      {icon === undefined ? null : <span className="[&_svg]:size-5.5">{icon}</span>}
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-body font-bold">{label}</span>
        {description === undefined || description === "" ? null : (
          <span className="truncate text-caption text-muted-foreground">{description}</span>
        )}
      </span>
      {aside}
      <ChevIcon className="size-5 text-muted-foreground" />
    </a>
  );
}
