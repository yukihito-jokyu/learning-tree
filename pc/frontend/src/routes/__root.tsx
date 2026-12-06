import { createRootRoute, Outlet, useLocation } from "@tanstack/react-router";
import { Toast } from "@learning-tree/ui/components/toast";
import { AppShell } from "../screens/app-shell/app-shell";
import { FolderSetupGate } from "../screens/folder-setup/folder-setup-gate";

const startupErrorPath = "/startup-error";

// 起動に失敗した画面は中核を呼ばずに、枠も付けずに出す。ほかの住所は、作業フォルダが決まるまで選ぶ画面に差し替え、決まったら全体の枠の中に出す
// 明暗は main.tsx の watchTheme が当てる
function RootLayout() {
  const pathname = useLocation({ select: (location) => location.pathname });
  const startupError = pathname === startupErrorPath;
  return (
    <>
      {startupError ? (
        <Outlet />
      ) : (
        <FolderSetupGate>
          <AppShell>
            <Outlet />
          </AppShell>
        </FolderSetupGate>
      )}
      <Toast />
    </>
  );
}

export const Route = createRootRoute({ component: RootLayout });
