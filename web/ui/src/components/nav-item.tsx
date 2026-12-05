import type * as React from "react";
import { cn } from "@learning-tree/ui/lib/utils";

type NavItemProps = React.ComponentProps<"a"> & {
  icon: React.ReactNode;
};

// 晴天の NavItem。PC の左のメニューの1項目。現在地は aria-current="page" を受けて示す
// 画面の住所の道具を知らないように <a> の props をそのまま受ける。pc は TanStack Router の createLink で包む
export function NavItem({ icon, className, children, ...props }: NavItemProps) {
  const current = props["aria-current"] === "page";
  return (
    <a
      data-slot="nav-item"
      className={cn(
        "flex min-h-11 items-center gap-3 rounded-md px-3 text-body text-sidebar-foreground no-underline transition-colors duration-120 ease-standard outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-sidebar [&_svg]:size-5 [&_svg]:shrink-0",
        current && "bg-sidebar-accent font-bold hover:bg-sidebar-accent",
        className,
      )}
      {...props}
    >
      {icon}
      {children}
    </a>
  );
}
