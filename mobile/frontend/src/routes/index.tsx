import { createFileRoute, redirect } from "@tanstack/react-router";

// 最初の住所はプロジェクトの一覧にする（TabBar の最初の項目。作業役の案（人の確認待ち、#78））。
// #75 では設定の画面だけだったので設定にしていた（人が決めた（2026-12-09、PR #254 の質問で答えた））。
// redirect は Error ではないので、throw の指定で道具の中から投げさせる
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    redirect({ to: "/projects", replace: true, throw: true });
  },
});
