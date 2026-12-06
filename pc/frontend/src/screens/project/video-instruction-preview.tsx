import { cn } from "@learning-tree/ui/lib/utils";
import { previewParts } from "./video-create-fields";

type VideoInstructionPreviewProps = {
  // 選んだテンプレートの指示文
  body: string;
  // 差し込む項目の名前と、置き換える値
  values: Record<string, string>;
};

const partClass = {
  text: "",
  value: "font-bold text-link",
  pending: "text-muted-foreground",
} as const;

// 送られる文の例（ui.md）。デザインの BandMapD.dc.html の「AIへの指示文」の箱に、差し込んだ値の色を変えて出す
export function VideoInstructionPreview({ body, values }: VideoInstructionPreviewProps) {
  return (
    <section aria-labelledby="video-instruction-preview" className="flex flex-col gap-2">
      <h3 id="video-instruction-preview" className="text-caption font-bold">
        送られる文の例
      </h3>
      <p className="rounded-md border border-border bg-background px-4 py-3 text-label whitespace-pre-wrap">
        {previewParts(body, values).map((part) => (
          <span key={part.at} className={cn(partClass[part.kind])}>
            {part.text}
          </span>
        ))}
      </p>
    </section>
  );
}
