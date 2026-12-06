import { useEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import { createRootRoute, Outlet, useLocation } from "@tanstack/react-router";
import { Toast } from "@learning-tree/ui/components/toast";
import { useNotifications } from "../notifications";
import { appSettingListQueryOptions } from "../queries/app-setting";
import { AppShell } from "../screens/app-shell/app-shell";
import { FolderSetupGate } from "../screens/folder-setup/folder-setup-gate";
import { applyTheme, themeKey, toTheme } from "../theme";

const startupErrorPath = "/startup-error";

// 起動に失敗した画面は中核を呼ばずに、枠も付けずに出す。ほかの住所は、作業フォルダが決まるまで選ぶ画面に差し替え、決まったら全体の枠の中に出す
// 明暗は、記録を読むまでと起動に失敗した画面では端末に合わせ、読んだら記録の theme に合わせる
function RootLayout() {
  const pathname = useLocation({ select: (location) => location.pathname });
  const startupError = pathname === startupErrorPath;
  const { data } = useQuery({ ...appSettingListQueryOptions(), enabled: !startupError });
  const theme = toTheme(startupError ? undefined : data?.find((setting) => setting.key === themeKey)?.value);

  useEffect(() => applyTheme(theme), [theme]);
  useNotifications();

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
