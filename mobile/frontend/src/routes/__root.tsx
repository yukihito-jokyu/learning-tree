import { createRootRoute, Outlet } from "@tanstack/react-router";
import { TabBar } from "@learning-tree/ui/components/tab-bar";
import { Toast } from "@learning-tree/ui/components/toast";
import { FolderIcon } from "@learning-tree/ui/icons/folder";
import { GitBranchIcon } from "@learning-tree/ui/icons/git-branch";
import { UserIcon } from "@learning-tree/ui/icons/user";
import { QueueTab } from "../screens/app-shell/queue-tab";
import { TabLink } from "../screens/app-shell/tab-link";

// 最上位の画面のプロジェクト・頼む・設定を、デザインの PhoneRequest2.dc.html の並びで TabBar に置く。デザインの「キュー」は、
// それを作る #79 で足す（人が決めた（2026-12-09、PR #260 の質問で答えた））。置く所はデザインのとおり「頼む」と「設定」の間
// （人が決めた（2026-12-10、PR #270 の質問で答えた））。画面は TabBar の上で送り、TabBar は下に固定する。#79 で「キュー」を足した
function RootLayout() {
  return (
    <div className="flex h-dvh flex-col bg-background text-foreground">
      <div className="min-h-0 flex-1 overflow-y-auto">
        <Outlet />
      </div>
      <TabBar aria-label="タブ" className="shrink-0">
        <TabLink to="/projects" icon={<FolderIcon />}>
          プロジェクト
        </TabLink>
        <TabLink to="/request" icon={<GitBranchIcon />}>
          頼む
        </TabLink>
        <QueueTab />
        <TabLink to="/settings" icon={<UserIcon />}>
          設定
        </TabLink>
      </TabBar>
      <Toast />
    </div>
  );
}

export const Route = createRootRoute({ component: RootLayout });
