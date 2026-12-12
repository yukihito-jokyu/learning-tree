import { NotifySection } from "./notify-section";
import { PcSection } from "./pc-section";

// スマホアプリの設定の画面（ui.md の「スマホアプリ キューと設定」の設定）。「PC」と「お知らせ」の区画を置く（#293）。
// 最上位の画面なので、題を左に置く（mobile-implement の patterns 5）
export function SettingsScreen() {
  return (
    <main className="flex flex-col gap-4 px-5 pt-5 pb-6">
      <h1 className="text-title">設定</h1>
      <PcSection />
      <NotifySection />
    </main>
  );
}
