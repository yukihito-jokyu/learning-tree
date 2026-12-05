import type { ReactNode } from "react";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import { GlobeIcon } from "@learning-tree/ui/icons/globe";
import { LayoutTemplateIcon } from "@learning-tree/ui/icons/layout-template";
import { ListOrderedIcon } from "@learning-tree/ui/icons/list-ordered";
import { SettingsIcon } from "@learning-tree/ui/icons/settings";
import { NavLink } from "./nav-link";

type AppShellProps = {
  // 右の領域に出す画面
  children: ReactNode;
};

// PCアプリの全体の枠。左のメニューは窓の高さに固定し、右の領域だけをスクロールする
// 左のメニューを先に置き、Tab で左のメニューから右の領域へ移る
export function AppShell({ children }: AppShellProps) {
  return (
    <div className="flex h-screen bg-background text-foreground">
      <nav
        aria-label="メニュー"
        className="flex w-55 shrink-0 flex-col gap-1 overflow-y-auto border-r border-border bg-sidebar p-3"
      >
        <NavLink to="/projects" icon={<FolderTreeIcon />}>
          プロジェクト
        </NavLink>
        <NavLink to="/templates" icon={<LayoutTemplateIcon />}>
          テンプレート
        </NavLink>
        <NavLink to="/queue" icon={<ListOrderedIcon />}>
          作成キュー
        </NavLink>
        <NavLink to="/publish" icon={<GlobeIcon />}>
          Web公開
        </NavLink>
        <NavLink to="/settings" icon={<SettingsIcon />}>
          設定
        </NavLink>
      </nav>
      <main className="min-w-0 flex-1 overflow-y-auto">{children}</main>
    </div>
  );
}
