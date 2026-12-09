import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createRouter, RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { watchSystemTheme } from "@learning-tree/ui/lib/system-theme";
import "./index.css";
import { routeTree } from "./routeTree.gen";

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
const router = createRouter({ routeTree });

declare module "@tanstack/react-router" {
  // oxlint-disable-next-line typescript/consistent-type-definitions -- TanStack Router の型の登録は interface の合成でしか書けない
  interface Register {
    router: typeof router;
  }
}

watchSystemTheme();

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
