import { TextField } from "@learning-tree/ui/components/text-field";
import type { TemplateKind } from "../../template-fields";
import { TemplateBodyField } from "./template-body-field";
import type { TemplateForm } from "./use-template-form";

type TemplateContentFieldsProps = {
  kind: TemplateKind;
  form: TemplateForm;
};

// 作る画面と直す画面で共有する、名前・説明・長さの欄と、指示文の欄と差し込む項目と送られる文の例（ui.md）
export function TemplateContentFields({ kind, form }: TemplateContentFieldsProps) {
  const { content, change, nameRef, descriptionRef, lengthLabelRef, bodyRef, shown } = form;
  return (
    <>
      <TextField
        ref={nameRef}
        label="名前"
        value={content.name}
        error={shown.name}
        onChange={(event) => {
          change("name", event.target.value);
        }}
      />
      <TextField
        ref={descriptionRef}
        label="説明（なくてもかまいません）"
        value={content.description}
        error={shown.description}
        onChange={(event) => {
          change("description", event.target.value);
        }}
      />
      <TextField
        ref={lengthLabelRef}
        label="長さ（{長さ} に入ります。例：3分）"
        value={content.lengthLabel}
        error={shown.lengthLabel}
        onChange={(event) => {
          change("lengthLabel", event.target.value);
        }}
      />
      <TemplateBodyField
        kind={kind}
        body={content.body}
        lengthLabel={content.lengthLabel}
        error={shown.body}
        bodyRef={bodyRef}
        onChange={(body) => {
          change("body", body);
        }}
      />
    </>
  );
}
