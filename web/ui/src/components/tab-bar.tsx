import type * as React from "react";
import { cn } from "@learning-tree/ui/lib/utils";

type TabBarProps = React.ComponentProps<"nav">;

// 晴天の TabBar（rules 3.3）。スマホの最上位の画面の切り替え。項目は TabBarItem で3〜5個並べる。スマホだけ
export function TabBar({ className, ...props }: TabBarProps) {
  return <nav data-slot="tab-bar" className={cn("z-10 flex border-t border-border bg-card", className)} {...props} />;
}

type TabBarItemProps = React.ComponentProps<"a"> & {
  icon: React.ReactNode;
};

// TabBar の1項目。現在地は aria-current="page" を受け、アイコンと文字を text-link と太字にする
// 画面の住所の道具を知らないように <a> の props をそのまま受ける。mobile は TanStack Router の createLink で包む
export function TabBarItem({ icon, className, children, ...props }: TabBarItemProps) {
  const current = props["aria-current"] === "page";
  return (
    <a
      data-slot="tab-bar-item"
      className={cn(
        "flex min-h-14 min-w-11 flex-1 flex-col items-center justify-center gap-0.5 text-micro text-muted-foreground no-underline outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset [&_svg]:size-5.5 [&_svg]:shrink-0",
        current && "font-bold text-link",
        className,
      )}
      {...props}
    >
      {icon}
      {children}
    </a>
  );
}
