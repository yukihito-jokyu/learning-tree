import { PcSection } from "./pc-section";

// スマホアプリの設定の画面（ui.md の「スマホアプリ キューと設定」の設定）。今は「PC」の区画だけを置く。
// 最上位の画面なので、題を左に置く（mobile-implement の patterns 5）
export function SettingsScreen() {
  return (
    <main className="flex min-h-screen flex-col gap-4 bg-background px-5 pt-5 pb-6 text-foreground">
      <h1 className="text-title">設定</h1>
      <PcSection />
    </main>
  );
}
