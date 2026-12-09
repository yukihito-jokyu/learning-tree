import { createRootRoute, Outlet } from "@tanstack/react-router";
import { Toast } from "@learning-tree/ui/components/toast";

// 最上位の画面がまだ設定の1つだけなので、TabBar を置かずに画面をそのまま出す。人が決めた（2026-12-09、PR #254 の質問で答えた）
function RootLayout() {
  return (
    <>
      <Outlet />
      <Toast />
    </>
  );
}

export const Route = createRootRoute({ component: RootLayout });
