import { createRootRoute, Outlet } from "@tanstack/react-router";
import { TabBar } from "@learning-tree/ui/components/tab-bar";
import { Toast } from "@learning-tree/ui/components/toast";
import { FolderIcon } from "@learning-tree/ui/icons/folder";
import { UserIcon } from "@learning-tree/ui/icons/user";
import { TabLink } from "../screens/app-shell/tab-link";

// 最上位の画面はプロジェクトと設定の2つなので、TabBar にその2つを置く。デザインの「頼む」と「キュー」は、それを作る #77・#79 で足す
// （人が決めた（2026-12-09、PR #260 の質問で答えた）。ui.md の TabBar の3〜5個は、#77 が入るまでの例外）。画面は TabBar の上で送り、TabBar は下に固定する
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
        <TabLink to="/settings" icon={<UserIcon />}>
          設定
        </TabLink>
      </TabBar>
      <Toast />
    </div>
  );
}

export const Route = createRootRoute({ component: RootLayout });
