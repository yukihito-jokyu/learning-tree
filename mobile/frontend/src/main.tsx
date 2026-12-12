import { QueryClientProvider } from "@tanstack/react-query";
import { createHashHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { watchSystemTheme } from "@learning-tree/ui/lib/system-theme";
import "./index.css";
import { subscribeNotifications } from "./notifications";
import { createQueryClient, readDeviceOnStart } from "./query-client";
import { routeTree } from "./routeTree.gen";
import { stackQueueBelowSheet } from "./screens/queue/queue-history";

const queryClient = createQueryClient();
subscribeNotifications(queryClient);
// 起動のときにつないでいるかを読んでおく。起動のときの知らせの登録で断られて鍵が消えたら、読み直した値の替わり目で
// 設定の「PC」の区画に理由の帯を出すため（query-client.ts の watchPairedDrop。#318）
void readDeviceOnStart(queryClient);
// 履歴の状態が無いのは、文書を読み込んだ直後の最初の項目。createHashHistory がすぐ状態を置くので、その前に読む
const firstEntry = globalThis.history.state === null;
const history = createHashHistory();
stackQueueBelowSheet(history, firstEntry);
const router = createRouter({ routeTree, history });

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
