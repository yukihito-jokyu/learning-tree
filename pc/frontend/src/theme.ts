import type { QueryClient } from "@tanstack/react-query";
import { appSettingListQueryOptions } from "./queries/app-setting";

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

// watchTheme は <html> の data-theme を、記録の明暗の設定と端末の明暗に合わせ続ける。設定の一覧を読み直すたびと、
// 端末の明暗が切り替わるたびに当て直す。一覧を読むまで（起動に失敗した画面では読まない）と、theme が無いときは端末に合わせる。
// アプリと同じ寿命なので main.tsx で1回だけ呼ぶ。返す関数で見るのをやめる
export function watchTheme(queryClient: QueryClient): () => void {
  const listKey = appSettingListQueryOptions().queryKey;
  const apply = () => {
    const theme = toTheme(queryClient.getQueryData(listKey)?.find((setting) => setting.key === themeKey)?.value);
    const next = theme === "dark" || (theme === "system" && darkQuery.matches) ? "dark" : "light";
    if (document.documentElement.dataset.theme !== next) {
      document.documentElement.dataset.theme = next;
    }
  };
  apply();
  const unsubscribe = queryClient.getQueryCache().subscribe(apply);
  darkQuery.addEventListener("change", apply);
  return () => {
    unsubscribe();
    darkQuery.removeEventListener("change", apply);
  };
}
