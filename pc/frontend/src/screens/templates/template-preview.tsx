import { cn } from "@learning-tree/ui/lib/utils";
import { previewParts, previewSource } from "./template-fields";
import type { TemplateKind } from "./template-fields";

type TemplatePreviewProps = {
  kind: TemplateKind;
  body: string;
  lengthLabel: string;
};

const partClass = {
  text: "",
  value: "font-bold text-link",
  unknown: "rounded-sm bg-destructive-soft px-1 font-bold text-destructive",
} as const;

// 送られる文の例（ui.md）。差し込む項目は例の値に置き換えて色を変え、差し込めない名前は誤りの色で残す。例は保存しない
export function TemplatePreview({ kind, body, lengthLabel }: TemplatePreviewProps) {
  return (
    <section aria-labelledby="template-preview" className="flex flex-col gap-2">
      <h2 id="template-preview" className="text-caption font-bold">
        送られる文の例 <span className="font-normal text-muted-foreground">— {previewSource(kind)}</span>
      </h2>
      {body === "" ? (
        <p className="rounded-md border border-dashed border-border px-4 py-3 text-label text-muted-foreground">
          指示文を書くと、ここに実際に送られる文の例が出ます。
        </p>
      ) : (
        <p className="rounded-md bg-background px-4 py-3 text-body whitespace-pre-wrap">
          {previewParts(kind, body, lengthLabel).map((part) => (
            <span key={part.at} className={cn(partClass[part.kind])}>
              {part.text}
            </span>
          ))}
        </p>
      )}
    </section>
  );
}
