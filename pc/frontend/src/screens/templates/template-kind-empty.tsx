import { Button } from "@learning-tree/ui/components/button";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { LayoutTemplateIcon } from "@learning-tree/ui/icons/layout-template";
import { templateKinds } from "./template-fields";
import type { TemplateKind } from "./template-fields";

type TemplateKindEmptyProps = {
  // 選んでいる種類
  kind: TemplateKind;
  // 「テンプレートを作る」で呼ぶ。作るモーダルを開く
  onCreate: () => void;
};

// 選んだ種類のテンプレートがまだ無いときに、編集の区画の代わりに出す
export function TemplateKindEmpty({ kind, onCreate }: TemplateKindEmptyProps) {
  // 種類の呼び名（元の動画用・派生用）
  const kindLabel = templateKinds.find((k) => k.value === kind)?.label ?? "";
  return (
    <div className="min-w-0 grow-999 basis-115 rounded-lg border border-border bg-card p-6">
      <EmptyState
        icon={<LayoutTemplateIcon className="size-8" />}
        title={`${kindLabel}のテンプレートはまだありません。`}
        description="「テンプレートを作る」から、AI への指示文を作ってください。"
        action={<Button onClick={onCreate}>テンプレートを作る</Button>}
      />
    </div>
  );
}
