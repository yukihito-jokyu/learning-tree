import { createRootRoute, Outlet, useLocation } from "@tanstack/react-router";
import { Toast } from "@learning-tree/ui/components/toast";
import { FolderSetupGate } from "../screens/folder-setup/folder-setup-gate";

const startupErrorPath = "/startup-error";

// 起動に失敗した画面は中核を呼ばずに出す。ほかの住所は、作業フォルダが決まるまで選ぶ画面に差し替える
function RootLayout() {
  const pathname = useLocation({ select: (location) => location.pathname });
  return (
    <>
      {pathname === startupErrorPath ? (
        <Outlet />
      ) : (
        <FolderSetupGate>
          <Outlet />
        </FolderSetupGate>
      )}
      <Toast />
    </>
  );
}

export const Route = createRootRoute({ component: RootLayout });
