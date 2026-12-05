import { createFileRoute, redirect } from "@tanstack/react-router";

// 最初の住所はプロジェクトの画面にする。redirect は Error ではないので、throw の指定で道具の中から投げさせる
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    redirect({ to: "/projects", replace: true, throw: true });
  },
});
