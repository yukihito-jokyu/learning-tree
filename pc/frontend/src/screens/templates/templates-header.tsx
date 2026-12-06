import { Button } from "@learning-tree/ui/components/button";
import { PlusIcon } from "@learning-tree/ui/icons/plus";

type TemplatesHeaderProps = {
  // 「テンプレートを作る」で呼ぶ。作るモーダルを開く
  onCreate: () => void;
};

// 見出しの行。題と説明を左に、「テンプレートを作る」を右に並べる（デザインの Templates.dc.html）
export function TemplatesHeader({ onCreate }: TemplatesHeaderProps) {
  return (
    <div className="flex flex-wrap items-center gap-4">
      <div className="mr-auto flex flex-col gap-0.5">
        <h1 className="text-title">テンプレート</h1>
        <p className="text-label text-muted-foreground">
          AI への指示文のひな形です。すべてのプロジェクトで共有し、プロジェクトごとに既定を選べます。
        </p>
      </div>
      <Button onClick={onCreate}>
        <PlusIcon className="size-5" />
        テンプレートを作る
      </Button>
    </div>
  );
}
