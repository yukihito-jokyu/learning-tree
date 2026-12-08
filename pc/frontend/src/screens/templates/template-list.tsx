import { Badge } from "@learning-tree/ui/components/badge";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { formatDate } from "@learning-tree/ui/lib/format";
import { cn } from "@learning-tree/ui/lib/utils";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { templateKinds } from "./template-fields";
import type { TemplateKind } from "./template-fields";

type TemplateListProps = {
  kind: TemplateKind;
  // 選んでいる種類のテンプレート（最後に保存した順）
  templates: readonly TemplateResponse[];
  selectedId: string | undefined;
  // 保存していない変更のあるテンプレートの、今の欄の名前
  editedNames: ReadonlyMap<string, string>;
  onKindChange: (kind: TemplateKind) => void;
  onSelect: (templateId: string) => void;
};

const kindHints: Record<TemplateKind, string> = {
  root: "ツリーの「動画を作る」で選べます。",
  derive: "ツリーの「ここから切り出す」で選べます。",
};

// 一覧の行の補足。保存済みは長さと使った回数と保存した日（ui.md の「使った回数・保存した日時」）
function rowMeta(template: TemplateResponse): string {
  if (template.state === "draft") {
    return "まだ保存していません";
  }
  const parts = [`${template.useCount}回使用`, `${formatDate(template.updatedAt)}に保存`];
  return (template.lengthLabel === "" ? parts : [template.lengthLabel, ...parts]).join(" · ");
}

// 左の区画。種類の切り替えと、その種類の一覧（ui.md）。どれかのプロジェクトの既定には「既定」と、下書きには「下書き」と、
// 保存していない変更には点と文で示す
export function TemplateList({ kind, templates, selectedId, editedNames, onKindChange, onSelect }: TemplateListProps) {
  return (
    <section
      aria-label="テンプレートの一覧"
      className="flex max-w-68 min-w-0 grow basis-60 flex-col gap-3 rounded-lg border border-border bg-card p-4"
    >
      <SegmentedControl
        legend="種類"
        name="template-kind"
        options={templateKinds}
        value={kind}
        onValueChange={onKindChange}
      />
      <p className="text-caption text-muted-foreground">{kindHints[kind]}</p>
      {templates.length === 0 ? (
        <p className="border-t border-border pt-3 text-label text-muted-foreground">まだありません。</p>
      ) : (
        <ul className="flex flex-col">
          {templates.map((t) => {
            const edited = editedNames.get(t.id);
            const name = (edited ?? t.name).trim() === "" ? "（名前なし）" : (edited ?? t.name);
            const selected = t.id === selectedId;
            return (
              <li key={t.id}>
                <button
                  type="button"
                  // 削除の後に、次に選ばれる行へフォーカスを移すときの目印（useTemplateDelete）
                  data-template-id={t.id}
                  aria-current={selected ? true : undefined}
                  onClick={() => {
                    onSelect(t.id);
                  }}
                  className={cn(
                    "flex min-h-14 w-full items-center gap-2 rounded-md border-t border-border px-3 py-2 text-left transition-colors duration-120 ease-standard outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset",
                    selected && "bg-accent",
                  )}
                >
                  <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <span className="truncate text-body font-bold">{name}</span>
                    <span className="text-caption text-muted-foreground">{rowMeta(t)}</span>
                  </span>
                  {t.isDefault ? <Badge>既定</Badge> : null}
                  {t.state === "draft" ? <Badge kind="warning">下書き</Badge> : null}
                  {edited === undefined ? null : (
                    <>
                      <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-warning" />
                      <span className="sr-only">保存していない変更あり</span>
                    </>
                  )}
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
