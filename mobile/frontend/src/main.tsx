import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createHashHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { watchSystemTheme } from "@learning-tree/ui/lib/system-theme";
import "./index.css";
import { subscribeNotifications } from "./notifications";
import { routeTree } from "./routeTree.gen";

// 中核は同じ端末の中なので、取得の失敗は繰り返さない
const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
subscribeNotifications(queryClient);
const router = createRouter({ routeTree, history: createHashHistory() });

declare module "@tanstack/react-router" {
  // oxlint-disable-next-line typescript/consistent-type-definitions -- TanStack Router の型の登録は interface の合成でしか書けない
  interface Register {
    router: typeof router;
  }
}

const root = document.querySelector("#root");
if (root === null) {
  throw new Error("#root が見つからない");
}

watchSystemTheme();

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
