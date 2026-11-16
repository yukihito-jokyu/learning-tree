import "@lt/ui/tokens.css";
import "./page.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { YouTubeCheck } from "./YouTubeCheck";

// 公開ページは端末の明暗に合わせ、何も保存しない（F019・T026）。
function App() {
  if (location.pathname === "/p/__yt-check") return <YouTubeCheck />;
  return (
    <main className="page">
      <h1>公開ページ（検証）</h1>
    </main>
  );
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
