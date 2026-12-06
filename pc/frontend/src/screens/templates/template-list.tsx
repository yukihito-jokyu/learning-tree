import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { LayoutTemplateIcon } from "@learning-tree/ui/icons/layout-template";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { templateKinds } from "../../template-fields";

type TemplateListProps = {
  templates: readonly TemplateResponse[];
};

// 種類ごとの一覧（ui.md）。下書きには「下書き」と示す。右の「直す」で中身を直す画面を開く
export function TemplateList({ templates }: TemplateListProps) {
  if (templates.length === 0) {
    return (
      <EmptyState
        icon={<LayoutTemplateIcon className="size-8" />}
        title="テンプレートはまだありません。"
        description="「テンプレートを作る」から、AI への指示文を作ってください。"
      />
    );
  }
  return (
    <div className="flex flex-col gap-8">
      {templateKinds.map((kind) => {
        const items = templates.filter((t) => t.kind === kind.value);
        return (
          <section key={kind.value} aria-labelledby={`template-kind-${kind.value}`} className="flex flex-col gap-2">
            <h2 id={`template-kind-${kind.value}`} className="text-heading">
              {kind.label}
            </h2>
            {items.length === 0 ? (
              <p className="text-label text-muted-foreground">まだありません。</p>
            ) : (
              <ul className="border-b border-border">
                {items.map((t) => {
                  const name = t.name === "" ? "（名前なし）" : t.name;
                  return (
                    <li key={t.id} className="flex min-h-14 items-center gap-3 border-t border-border px-4.5 py-2">
                      <LayoutTemplateIcon className="size-5.5 shrink-0" />
                      <span className="min-w-0 flex-1 truncate text-body font-bold">{name}</span>
                      {t.state === "draft" ? <span className="text-caption text-muted-foreground">下書き</span> : null}
                      <Link
                        to="/templates/$templateId/edit"
                        params={{ templateId: t.id }}
                        aria-label={`${name}を直す`}
                        className={buttonVariants({ variant: "outline" })}
                      >
                        直す
                      </Link>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>
        );
      })}
    </div>
  );
}
