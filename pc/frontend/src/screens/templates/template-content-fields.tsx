import { TextArea } from "@learning-tree/ui/components/text-area";
import { TextField } from "@learning-tree/ui/components/text-field";
import { RequiredPlaceholders } from "./required-placeholders";
import { fieldExamples } from "./template-fields";
import { TemplatePreview } from "./template-preview";
import type { TemplateForm } from "./use-template-form";

type TemplateContentFieldsProps = {
  form: TemplateForm;
};

// 書いている位置の文。文の最後か、何文字目か（文字は Unicode の符号位置で数える）
function caretText(body: string, caret: number | null): string {
  if (caret === null || caret >= body.length) {
    return "文の最後";
  }
  return `${Array.from(body.slice(0, caret)).length + 1}文字目`;
}

// テンプレートの画面の、名前・長さ・説明・指示文の欄と、必ず入れる項目の印と、送られる文の例（ui.md）
export function TemplateContentFields({ form }: TemplateContentFieldsProps) {
  const {
    kind,
    placeholderCheck,
    content,
    change,
    caret,
    trackCaret,
    nameRef,
    descriptionRef,
    lengthLabelRef,
    bodyRef,
    shown,
  } = form;
  return (
    <>
      <div className="grid grid-cols-3 gap-3">
        <div className="col-span-2">
          <TextField
            ref={nameRef}
            label="名前"
            value={content.name}
            error={shown.name}
            onChange={(event) => {
              change("name", event.target.value);
            }}
          />
        </div>
        <TextField
          ref={lengthLabelRef}
          label="長さ"
          placeholder="例：3分"
          value={content.lengthLabel}
          error={shown.lengthLabel}
          onChange={(event) => {
            change("lengthLabel", event.target.value);
          }}
        />
      </div>
      <TextField
        ref={descriptionRef}
        label="説明（なくてもかまいません）"
        placeholder={fieldExamples[kind].description}
        value={content.description}
        error={shown.description}
        onChange={(event) => {
          change("description", event.target.value);
        }}
      />
      <div className="flex flex-col gap-2">
        <TextArea
          ref={bodyRef}
          label="指示文"
          labelAside={`差し込む位置：${caretText(content.body, caret)}`}
          placeholder={fieldExamples[kind].body}
          value={content.body}
          error={shown.body}
          onChange={(event) => {
            change("body", event.target.value);
            trackCaret();
          }}
          onSelect={trackCaret}
        />
        <RequiredPlaceholders kind={kind} used={placeholderCheck.used} />
      </div>
      <TemplatePreview kind={kind} body={content.body} lengthLabel={content.lengthLabel} />
    </>
  );
}
