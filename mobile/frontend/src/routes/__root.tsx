import { createRootRoute, Outlet } from "@tanstack/react-router";
import { Toast } from "@learning-tree/ui/components/toast";

// 最上位の画面がまだ設定の1つだけなので、TabBar を置かずに画面をそのまま出す。作業役の案（人の確認待ち、#75）
function RootLayout() {
  return (
    <>
      <Outlet />
      <Toast />
    </>
  );
}

export const Route = createRootRoute({ component: RootLayout });
