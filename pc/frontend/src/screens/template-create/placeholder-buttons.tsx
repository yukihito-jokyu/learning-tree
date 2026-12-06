import { Button } from "@learning-tree/ui/components/button";
import { placeholders } from "../../template-fields";
import type { TemplateKind } from "../../template-fields";

type PlaceholderButtonsProps = {
  kind: TemplateKind;
  // 押した項目の名前を、指示文の書いている位置へ入れる
  onInsert: (name: string) => void;
};

// 差し込む項目の一覧と「差し込む」（ui.md）。必ず入れる項目には「必ず」と示す
export function PlaceholderButtons({ kind, onInsert }: PlaceholderButtonsProps) {
  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-2 text-caption font-bold text-foreground">
        差し込む項目（押すと、指示文の書いている位置に入ります）
      </legend>
      <ul className="flex flex-wrap gap-2">
        {placeholders[kind].map((p) => (
          <li key={p.name}>
            <Button
              variant="outline"
              aria-label={`{${p.name}}を差し込む${p.required ? "（必ず入れる項目）" : ""}`}
              onClick={() => {
                onInsert(p.name);
              }}
            >
              {`{${p.name}}`}
              {p.required ? <span className="text-caption text-muted-foreground">必ず</span> : null}
            </Button>
          </li>
        ))}
      </ul>
    </fieldset>
  );
}
