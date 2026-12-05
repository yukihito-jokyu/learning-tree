// 明暗の設定の名前（app_settings の key）
export const themeKey = "theme";

// 明暗の設定の値。system は端末の明暗に合わせる
export type Theme = "system" | "light" | "dark";

const themes: readonly Theme[] = ["system", "light", "dark"];

// 記録に theme が無いときと、知らない値のときは端末に合わせる
export function toTheme(value: string | undefined): Theme {
  return themes.find((theme) => theme === value) ?? "system";
}

const darkQuery = globalThis.matchMedia("(prefers-color-scheme: dark)");

// applyTheme は <html> の data-theme を明暗の設定に合わせる。端末の明暗が切り替わったら当て直し、system ならその場で追いつく
// 返す関数で、端末の明暗を見るのをやめる
export function applyTheme(theme: Theme): () => void {
  const apply = () => {
    const dark = theme === "dark" || (theme === "system" && darkQuery.matches);
    document.documentElement.dataset.theme = dark ? "dark" : "light";
  };
  apply();
  darkQuery.addEventListener("change", apply);
  return () => {
    darkQuery.removeEventListener("change", apply);
  };
}
