import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { LayoutTemplateIcon } from "@learning-tree/ui/icons/layout-template";

type TemplateKindEmptyProps = {
  // 種類の呼び名（元の動画用・派生用）
  kindLabel: string;
};

// 選んだ種類のテンプレートがまだ無いときに、編集の区画の代わりに出す
export function TemplateKindEmpty({ kindLabel }: TemplateKindEmptyProps) {
  return (
    <div className="min-w-0 grow-999 basis-115 rounded-lg border border-border bg-card p-6">
      <EmptyState
        icon={<LayoutTemplateIcon className="size-8" />}
        title={`${kindLabel}のテンプレートはまだありません。`}
        description="「テンプレートを作る」から、AI への指示文を作ってください。"
        action={
          <Link to="/templates/new" className={buttonVariants()}>
            テンプレートを作る
          </Link>
        }
      />
    </div>
  );
}
