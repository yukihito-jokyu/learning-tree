import { Badge } from "@learning-tree/ui/components/badge";
import { CheckIcon } from "@learning-tree/ui/icons/check";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { placeholders } from "./template-fields";
import type { TemplateKind } from "./template-fields";

type RequiredPlaceholdersProps = {
  kind: TemplateKind;
  // 指示文に入っている差し込める名前
  used: ReadonlySet<string>;
};

// 必ず入れる項目が指示文に入っているかの印（ui.md の「必ず入れる項目がそろうまで保存できない」）。色だけでなく印と文でも示す
export function RequiredPlaceholders({ kind, used }: RequiredPlaceholdersProps) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-caption font-bold">必ず入れる項目</span>
      {placeholders[kind]
        .filter((p) => p.required)
        .map((p) =>
          used.has(p.name) ? (
            <Badge key={p.name} kind="success">
              <CheckIcon />
              {p.name}
            </Badge>
          ) : (
            <Badge key={p.name} kind="destructive">
              <CircleAlertIcon />
              {p.name} がない
            </Badge>
          ),
        )}
    </div>
  );
}
