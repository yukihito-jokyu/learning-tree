import type { RefObject } from "react";
import { flushSync } from "react-dom";
import { TextArea } from "@learning-tree/ui/components/text-area";
import { previewBody } from "../../template-fields";
import type { TemplateKind } from "../../template-fields";
import { PlaceholderButtons } from "./placeholder-buttons";

type TemplateBodyFieldProps = {
  kind: TemplateKind;
  body: string;
  lengthLabel: string;
  error: string | undefined;
  bodyRef: RefObject<HTMLTextAreaElement | null>;
  onChange: (body: string) => void;
};

// 指示文の欄と、差し込む項目の一覧と、送られる文の例（ui.md）。例は保存しない
export function TemplateBodyField({ kind, body, lengthLabel, error, bodyRef, onChange }: TemplateBodyFieldProps) {
  // 書いている位置に {名前} を入れ、指示文の欄の入れた直後へ戻す（ui.md）
  const insert = (name: string) => {
    const text = `{${name}}`;
    const start = bodyRef.current?.selectionStart ?? body.length;
    const end = bodyRef.current?.selectionEnd ?? body.length;
    // 欄に新しい文が入ってから書く位置を決めるため、すぐに描き直す
    flushSync(() => {
      onChange(body.slice(0, start) + text + body.slice(end));
    });
    const caret = start + text.length;
    bodyRef.current?.focus();
    bodyRef.current?.setSelectionRange(caret, caret);
  };

  return (
    <>
      <PlaceholderButtons kind={kind} onInsert={insert} />
      <TextArea
        ref={bodyRef}
        label="指示文"
        value={body}
        error={error}
        onChange={(event) => {
          onChange(event.target.value);
        }}
      />
      <section aria-labelledby="template-preview" className="flex flex-col gap-2">
        <h2 id="template-preview" className="text-caption font-bold text-foreground">
          送られる文の例
        </h2>
        {body === "" ? (
          <p className="text-label text-muted-foreground">指示文を書くと、項目を例の値に置き換えた文が出ます。</p>
        ) : (
          <p className="rounded-md bg-muted px-4 py-3 text-body whitespace-pre-wrap">
            {previewBody(kind, body, lengthLabel)}
          </p>
        )}
      </section>
    </>
  );
}
