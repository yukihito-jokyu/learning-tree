import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { watchSystemTheme } from "@learning-tree/ui/lib/system-theme";
import "./index.css";

const root = document.querySelector("#root");
if (root === null) {
  throw new Error("#root が見つからない");
}

watchSystemTheme();

createRoot(root).render(
  <StrictMode>
    <main className="min-h-screen bg-background p-8 text-foreground">
      <h1 className="font-bold">学習ツリー</h1>
    </main>
  </StrictMode>,
);
