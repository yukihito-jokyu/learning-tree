import { createFileRoute, redirect } from "@tanstack/react-router";

// 最初の住所は設定の画面にする（今ある画面が設定だけのため。作業役の案（人の確認待ち、#75））。
// redirect は Error ではないので、throw の指定で道具の中から投げさせる
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    redirect({ to: "/settings", replace: true, throw: true });
  },
});
