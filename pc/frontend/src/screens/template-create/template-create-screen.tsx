import { useEffect, useRef, useState } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { showToast } from "@learning-tree/ui/components/toast";
import { checkTemplateFields, templateFields } from "../../template-fields";
import type { TemplateKind } from "../../template-fields";
import { TemplateBodyField } from "./template-body-field";
import { TemplateKindField } from "./template-kind-field";
import { useTemplateSave } from "./use-template-save";

// テンプレートを作る画面。「保存する」は検査して保存済みにし一覧へ戻る。「下書きを保存する」は検査なしで保存しこの画面に残る
export function TemplateCreateScreen() {
  const [kind, setKind] = useState<TemplateKind>("root");
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [lengthLabel, setLengthLabel] = useState("");
  const [body, setBody] = useState("");
  // 送る前の確かめで誤りが見つかったか。見つかった後は、入力に合わせて誤りを出し直す
  const [checked, setChecked] = useState(false);
  const { save, created, errors, clearError, pending } = useTemplateSave();
  const navigate = useNavigate();
  const nameRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);
  const lengthLabelRef = useRef<HTMLInputElement>(null);
  const bodyRef = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    nameRef.current?.focus();
  }, []);

  const fieldErrors = checkTemplateFields({ name, description, lengthLabel, body });
  const shown = { ...errors, ...(checked ? fieldErrors : {}) };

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
    // 名前が無いまま空の下書きを作らないよう、また文字数の誤りで名前の無い下書きが残らないよう、送る前に確かめる
    const invalid = templateFields.find((field) => fieldErrors[field] !== undefined);
    if (invalid !== undefined) {
      setChecked(true);
      clearError();
      const refs = { name: nameRef, description: descriptionRef, lengthLabel: lengthLabelRef, body: bodyRef };
      refs[invalid].current?.focus();
      return;
    }
    setChecked(false);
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
          error={shown.name}
          onChange={(event) => {
            setName(event.target.value);
          }}
        />
        <TextField
          ref={descriptionRef}
          label="説明（なくてもかまいません）"
          value={description}
          error={shown.description}
          onChange={(event) => {
            setDescription(event.target.value);
          }}
        />
        <TextField
          ref={lengthLabelRef}
          label="長さ（{長さ} に入ります。例：3分）"
          value={lengthLabel}
          error={shown.lengthLabel}
          onChange={(event) => {
            setLengthLabel(event.target.value);
          }}
        />
        <TemplateBodyField
          kind={kind}
          body={body}
          lengthLabel={lengthLabel}
          error={shown.body}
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
