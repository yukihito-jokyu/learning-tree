import { createFileRoute, redirect } from "@tanstack/react-router";
import { firstPath } from "../screens/app-shell/first-path";

// 最初の住所は、つないでいればプロジェクトの一覧、まだなら設定にする（人が決めた（2026-12-09、PR #260 の質問で答えた））。
// redirect は Error ではないので、throw の指定で道具の中から投げさせる
export const Route = createFileRoute("/")({
  beforeLoad: async () => {
    redirect({ to: await firstPath(), replace: true, throw: true });
  },
});
