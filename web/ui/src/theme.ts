// 明暗の切り替え（F019）。system は端末に合わせ、light・dark は利用者の選択を優先する。
// 点滅を避けるため、画面を描く前（main の最初）に applyTheme を呼ぶ。
export type ThemePref = "system" | "light" | "dark";

export function isThemePref(v: unknown): v is ThemePref {
  return v === "system" || v === "light" || v === "dark";
}

export function applyTheme(pref: ThemePref, root: HTMLElement = document.documentElement): void {
  if (pref === "system") root.removeAttribute("data-theme");
  else root.setAttribute("data-theme", pref);
}
