import { useEffect, useRef, useState } from "react";
import type { SyntheticEvent } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { Radio } from "@learning-tree/ui/components/radio";
import { TextField } from "@learning-tree/ui/components/text-field";
import { checkTemplateFields, isTemplateKind, templateKinds } from "./template-fields";
import type { TemplateKind } from "./template-fields";
import { useTemplateCreate } from "./use-template-create";
import type { CreatedDraft } from "./use-template-create";

// 種類ごとの、どこで使うかの説明（デザインの Templates.dc.html の「新しいテンプレート」）
const kindDescriptions: Record<TemplateKind, string> = {
  root: "「動画を作る」で元の動画を作るとき",
  derive: "帯の用語から派生を作るとき",
};

const kindOptions = templateKinds.map((kind) => ({
  value: kind.value,
  label: kind.label,
  description: kindDescriptions[kind.value],
}));

type TemplateCreateDialogProps = {
  // 開いたときに選んでおく種類。テンプレートの画面で今出している種類
  initialKind: TemplateKind;
  // 前に作って名前を入れられなかった下書き。あれば種類はその下書きのものに固定し、op=create をやり直さない
  draft: CreatedDraft | null;
  // 空の下書きを作った（op=create が通った）ときに呼ぶ
  onDraftCreated: (draft: CreatedDraft) => void;
  // 名前まで入れて作り終えたときに、その ID で呼ぶ
  onCreated: (templateId: string) => void;
  // 「やめる」・「閉じる」・Esc で呼ぶ
  onClose: () => void;
};

// テンプレートを作るモーダル（デザインの TemplateCreate.dc.html）。どこで使うか（種類）と名前を入れて下書きを作り、
// テンプレートの画面でそれを選んで閉じる（選ぶのは TemplatesScreen）。指示文などはテンプレートの画面の編集で書く
export function TemplateCreateDialog({
  initialKind,
  draft,
  onDraftCreated,
  onCreated,
  onClose,
}: TemplateCreateDialogProps) {
  const [kind, setKind] = useState(draft?.kind ?? initialKind);
  const [name, setName] = useState("");
  // 送る前の確かめで名前の誤りが見つかったか。見つかった後は、入力に合わせて誤りを出し直す
  const [checked, setChecked] = useState(false);
  const nameRef = useRef<HTMLInputElement>(null);
  const { run, created, errors, clearError, pending } = useTemplateCreate(draft, onDraftCreated);

  useEffect(() => {
    nameRef.current?.focus();
  }, []);

  // 中核が名前の誤りを返したら、名前の欄へ戻す
  useEffect(() => {
    if (errors.name !== undefined) {
      nameRef.current?.focus();
    }
  }, [errors.name]);

  const ruleError = checkTemplateFields({ name, description: "", lengthLabel: "", body: "" }).name;
  const nameError = checked && ruleError !== undefined ? ruleError : errors.name;

  const submit = async (event: SyntheticEvent<HTMLFormElement>) => {
    event.preventDefault();
    // 名前が無いまま空の下書きを作らないよう、送る前に確かめる
    if (ruleError !== undefined) {
      setChecked(true);
      clearError();
      nameRef.current?.focus();
      return;
    }
    setChecked(false);
    const templateId = await run(kind, name);
    if (templateId !== null) {
      onCreated(templateId);
    }
  };

  return (
    <FormDialog
      open
      title="新しいテンプレート"
      description="作ると下書きになります。指示文を書き、必ず入れる項目がそろうと保存できます。"
      closeButton
      closeDisabled={pending}
      onClose={onClose}
      className="max-w-140"
    >
      <form noValidate onSubmit={(event) => void submit(event)} className="flex flex-col gap-5">
        {errors.banner === null ? null : (
          <Banner kind="destructive" title={errors.banner.title} description={errors.banner.description} />
        )}
        <Radio
          legend={created ? "どこで使うか（下書きを作った後は変えられません）" : "どこで使うか"}
          name="new-template-kind"
          variant="card"
          options={kindOptions}
          value={kind}
          disabled={created}
          onValueChange={(next) => {
            if (isTemplateKind(next)) {
              setKind(next);
            }
          }}
        />
        <TextField
          ref={nameRef}
          label="名前"
          value={name}
          error={nameError}
          onChange={(event) => {
            setName(event.target.value);
          }}
        />
        <div className="flex justify-end gap-3">
          <Button variant="outline" disabled={pending} onClick={onClose}>
            やめる
          </Button>
          <Button type="submit" pending={pending}>
            作って編集する
          </Button>
        </div>
      </form>
    </FormDialog>
  );
}
