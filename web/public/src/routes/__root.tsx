import { createRootRoute, Outlet } from "@tanstack/react-router";
import { PageShell } from "../screens/page-shell/page-shell";

function RootLayout() {
  return (
    <PageShell>
      <Outlet />
    </PageShell>
  );
}

export const Route = createRootRoute({ component: RootLayout });
