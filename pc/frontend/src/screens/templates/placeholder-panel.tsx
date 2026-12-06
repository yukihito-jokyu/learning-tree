import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { CheckIcon } from "@learning-tree/ui/icons/check";
import { PlusIcon } from "@learning-tree/ui/icons/plus";
import { placeholderExample, placeholders } from "./template-fields";
import type { TemplateKind } from "./template-fields";

type PlaceholderPanelProps = {
  kind: TemplateKind;
  lengthLabel: string;
  // 指示文に入っている差し込める名前
  used: ReadonlySet<string>;
  // 押した項目の名前を、指示文の書いている位置へ入れる
  onInsert: (name: string) => void;
};

// 差し込める項目の一覧と「差し込む」（ui.md）。必ず入れる項目と、指示文に入っている項目を文で示す
export function PlaceholderPanel({ kind, lengthLabel, used, onInsert }: PlaceholderPanelProps) {
  return (
    <section
      aria-labelledby="placeholder-panel"
      className="flex max-w-90 min-w-0 grow basis-80 flex-col gap-1 rounded-lg border border-border bg-card px-5 pt-5 pb-2"
    >
      <h2 id="placeholder-panel" className="text-subheading">
        差し込める項目
      </h2>
      <p className="mb-2 text-caption text-muted-foreground">
        「差し込む」を押すと、指示文の差し込む位置に入ります。作るときに、ここに書いた例のような中身に置き換わります。
      </p>
      <ul>
        {placeholders[kind].map((p) => (
          <li key={p.name} className="flex flex-col gap-1 border-t border-border py-3">
            <div className="flex items-center gap-2">
              <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
                <Badge>{`{${p.name}}`}</Badge>
                {p.required ? <span className="text-caption font-bold text-warning">必ず</span> : null}
                {used.has(p.name) ? (
                  <span className="inline-flex items-center gap-0.5 text-caption font-bold text-success">
                    <CheckIcon className="size-3.5" />
                    入っています
                  </span>
                ) : null}
              </div>
              <Button
                variant="outline"
                aria-label={`「${p.name}」を差し込む`}
                onClick={() => {
                  onInsert(p.name);
                }}
              >
                <PlusIcon className="size-5" />
                差し込む
              </Button>
            </div>
            <span className="text-caption">{p.description}</span>
            <span className="text-caption text-muted-foreground">
              例：{placeholderExample(kind, p.name, lengthLabel)}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
