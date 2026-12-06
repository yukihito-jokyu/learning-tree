import { useEffect, useRef, useState } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { showToast } from "@learning-tree/ui/components/toast";
import { templateNameIsValid } from "../../template-fields";
import type { TemplateKind } from "../../template-fields";
import { TemplateBodyField } from "./template-body-field";
import { TemplateKindField } from "./template-kind-field";
import { useTemplateSave } from "./use-template-save";

const nameRuleText = "名前を入れてください。前後の空白を除いて、1文字以上100文字以下で入れられます。";

// テンプレートを作る画面。「保存する」は検査して保存済みにし一覧へ戻る。「下書きを保存する」は検査なしで保存しこの画面に残る
export function TemplateCreateScreen() {
  const [kind, setKind] = useState<TemplateKind>("root");
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [lengthLabel, setLengthLabel] = useState("");
  const [body, setBody] = useState("");
  const [nameChecked, setNameChecked] = useState(false);
  const { save, created, errors, clearError, pending } = useTemplateSave();
  const navigate = useNavigate();
  const nameRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);
  const lengthLabelRef = useRef<HTMLInputElement>(null);
  const bodyRef = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    nameRef.current?.focus();
  }, []);

  const nameError = nameChecked && !templateNameIsValid(name) ? nameRuleText : errors.name;

  // 誤りは該当の欄へ戻す
  useEffect(() => {
    const refs = [
      [errors.name, nameRef],
      [errors.description, descriptionRef],
      [errors.lengthLabel, lengthLabelRef],
      [errors.body, bodyRef],
    ] as const;
    refs.find(([fieldError]) => fieldError !== undefined)?.[1].current?.focus();
  }, [errors.name, errors.description, errors.lengthLabel, errors.body]);

  const run = async (asDraft: boolean) => {
    // 名前が無いまま空の下書きを作らないよう、送る前に名前を確かめる（ui.md の「必ず入れる項目がそろうまで保存できない」）
    if (!templateNameIsValid(name)) {
      setNameChecked(true);
      clearError();
      nameRef.current?.focus();
      return;
    }
    setNameChecked(false);
    const state = await save({ kind, name, description, lengthLabel, body }, asDraft);
    if (state === "draft") {
      showToast({ message: "下書きを保存しました" });
    } else if (state === "saved") {
      showToast({ message: "保存しました" });
      void navigate({ to: "/templates" });
    }
  };

  return (
    <div className="flex max-w-3xl flex-col gap-6 p-8">
      <h1 className="text-title">テンプレートを作る</h1>
      {errors.banner === null ? null : (
        <Banner kind="destructive" title={errors.banner.title} description={errors.banner.description} />
      )}
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void run(false);
        }}
        className="flex flex-col gap-6"
      >
        <TemplateKindField value={kind} locked={created} onChange={setKind} />
        <TextField
          ref={nameRef}
          label="名前"
          value={name}
          error={nameError}
          onChange={(event) => {
            setName(event.target.value);
          }}
        />
        <TextField
          ref={descriptionRef}
          label="説明（なくてもかまいません）"
          value={description}
          error={errors.description}
          onChange={(event) => {
            setDescription(event.target.value);
          }}
        />
        <TextField
          ref={lengthLabelRef}
          label="長さ（{長さ} に入ります。例：3分）"
          value={lengthLabel}
          error={errors.lengthLabel}
          onChange={(event) => {
            setLengthLabel(event.target.value);
          }}
        />
        <TemplateBodyField
          kind={kind}
          body={body}
          lengthLabel={lengthLabel}
          error={errors.body}
          bodyRef={bodyRef}
          onChange={setBody}
        />
        <div className="flex gap-3">
          <Button type="submit" pending={pending}>
            保存する
          </Button>
          <Button
            variant="outline"
            disabled={pending}
            onClick={() => {
              void run(true);
            }}
          >
            下書きを保存する
          </Button>
          <Link to="/templates" className={buttonVariants({ variant: "outline" })}>
            やめる
          </Link>
        </div>
      </form>
    </div>
  );
}
