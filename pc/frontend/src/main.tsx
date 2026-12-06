import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createHashHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./index.css";
import { subscribeNotifications } from "./notifications";
import { routeTree } from "./routeTree.gen";
import { watchTheme } from "./theme";

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
// 知らせの購読はアプリと同じ寿命なので外さない。開発中の作り直し（HMR）で二重に張らないよう、そのときだけ外す
const unsubscribeNotifications = subscribeNotifications(queryClient);
import.meta.hot?.dispose(unsubscribeNotifications);
// 明暗も同じく、アプリと同じ寿命で記録と端末の明暗を見る
const stopWatchingTheme = watchTheme(queryClient);
import.meta.hot?.dispose(stopWatchingTheme);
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

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
