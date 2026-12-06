import type { ReactNode } from "react";
import appIconUrl from "@learning-tree/ui/icons/app-icon.svg";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import { GlobeIcon } from "@learning-tree/ui/icons/globe";
import { LayoutTemplateIcon } from "@learning-tree/ui/icons/layout-template";
import { LstIcon } from "@learning-tree/ui/icons/lst";
import { UserIcon } from "@learning-tree/ui/icons/user";
import { NavLink } from "./nav-link";

type AppShellProps = {
  // 右の領域に出す画面
  children: ReactNode;
};

// PCアプリの全体の枠。左のメニューは上にロゴと名前、その下に5つの項目を置き、窓の高さに固定する。右の領域だけをスクロールする
// 左のメニューを先に置き、Tab で左のメニューから右の領域へ移る
export function AppShell({ children }: AppShellProps) {
  return (
    <div className="flex h-screen bg-background text-foreground">
      <nav
        aria-label="メニュー"
        className="flex w-50 shrink-0 flex-col gap-6 overflow-y-auto border-r border-border bg-sidebar px-3 py-6"
      >
        {/* 名前を横に書くので、ロゴの画像は読み上げない */}
        <div className="flex items-center gap-2.5 px-3">
          <img src={appIconUrl} alt="" className="size-7.5 shrink-0" />
          <span className="text-subheading">学習ツリー</span>
        </div>
        <div className="flex flex-col gap-0.5">
          <NavLink to="/projects" icon={<FolderTreeIcon />}>
            プロジェクト
          </NavLink>
          <NavLink to="/templates" icon={<LayoutTemplateIcon />}>
            テンプレート
          </NavLink>
          <NavLink to="/queue" icon={<LstIcon />}>
            作成キュー
          </NavLink>
          <NavLink to="/publish" icon={<GlobeIcon />}>
            Web公開
          </NavLink>
          <NavLink to="/settings" icon={<UserIcon />}>
            設定
          </NavLink>
        </div>
      </nav>
      {/* 輪は窓の端で切れないよう内側に描く */}
      <main
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- WKWebView はスクロールする要素を自動で Tab の止まり先にしない。押せるものが無い画面でも Tab で止まり矢印でスクロールできるようにする（role="region" でも同じ指摘になる）
        tabIndex={0}
        className="min-w-0 flex-1 overflow-y-auto outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
      >
        {children}
      </main>
    </div>
  );
}
