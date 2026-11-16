import "@lt/ui/tokens.css";
import "./app.css";
import { applyTheme, isThemePref, StatusLabel, type ThemePref } from "@lt/ui";
import { StrictMode, useState } from "react";
import { createRoot } from "react-dom/client";
import { Device } from "./Device";

function App({ initialTheme }: { initialTheme: ThemePref }) {
  const [theme, setTheme] = useState<ThemePref>(initialTheme);
  const choose = (t: ThemePref) => {
    setTheme(t);
    applyTheme(t);
    try {
      localStorage.setItem("theme", t);
    } catch {
      // 保存できなくても、この実行の間は選んだ明暗で表示する。
    }
  };

  return (
    <main className="screen">
      <h1 className="title">学習ツリー</h1>
      <Device />
      <p>
        <StatusLabel status="running" /> <StatusLabel status="done" /> <StatusLabel status="failed" />
      </p>
      <fieldset>
        <legend>明暗</legend>
        {(["system", "light", "dark"] as const).map((t) => (
          <label key={t}>
            <input type="radio" name="theme" checked={theme === t} onChange={() => choose(t)} />
            {{ system: "端末に合わせる", light: "明", dark: "暗" }[t]}
          </label>
        ))}
      </fieldset>
    </main>
  );
}

// 点滅を避けるため、明暗を決めてから描く。
let saved: string | null = null;
try {
  saved = localStorage.getItem("theme");
} catch {
  // 読めないときは端末に合わせる。
}
const initial: ThemePref = isThemePref(saved) ? saved : "system";
applyTheme(initial);
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App initialTheme={initial} />
  </StrictMode>,
);
