import { Link } from "@tanstack/react-router";
import { ChevIcon } from "@learning-tree/ui/icons/chev";

// 公開中のプロジェクトの一覧に戻るリンク。スマホの幅ではどの画面にも戻る操作を置く（設計書のフォーカスとキーボード操作）。
// PC の幅では上のロゴで戻れるので出さない
export function BackToTop() {
  return (
    <Link
      to="/"
      className="flex min-h-11 items-center gap-1 self-start rounded-md text-label font-bold text-link no-underline outline-none focus-visible:ring-2 focus-visible:ring-ring desktop:hidden"
    >
      <ChevIcon className="size-5 rotate-180" />
      公開中のプロジェクトに戻る
    </Link>
  );
}
