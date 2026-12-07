// watchSystemTheme は <html> の data-theme を端末の明暗（prefers-color-scheme）に合わせ、端末の明暗が切り替わるたびに当て直す。
// 明暗の設定を持たないスマホアプリと公開ページが、main.tsx で1回だけ呼ぶ。
// 明暗の決め方の正本はこの関数で、index.html の script（公開ページは public/theme.js）は最初の描画の前に同じ値を当てるだけ。
// 返す関数で見るのをやめる
export function watchSystemTheme(): () => void {
  const darkQuery = globalThis.matchMedia("(prefers-color-scheme: dark)");
  const apply = () => {
    document.documentElement.dataset.theme = darkQuery.matches ? "dark" : "light";
  };
  apply();
  darkQuery.addEventListener("change", apply);
  return () => {
    darkQuery.removeEventListener("change", apply);
  };
}
