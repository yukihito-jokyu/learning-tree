import { createFileRoute, redirect } from "@tanstack/react-router";

// 最初の住所は設定の画面にする（今ある画面が設定だけのため。人が決めた（2026-12-09、PR #254 の質問で答えた））。
// redirect は Error ではないので、throw の指定で道具の中から投げさせる
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    redirect({ to: "/settings", replace: true, throw: true });
  },
});
