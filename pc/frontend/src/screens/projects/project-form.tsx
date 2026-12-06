import { useEffect, useRef, useState } from "react";
import type { SyntheticEvent } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { nameIsValid, nameRuleText, splitProjectError } from "./project-fields";
import type { ProjectFormValues } from "./project-fields";
import { ProjectTemplateField } from "./project-template-field";

type ProjectFormProps = {
  // 欄の初めの値。既定のテンプレートの空は選んでいない
  initial: ProjectFormValues;
  // 送った結果の誤り。無ければ null
  error: unknown;
  // 送っている間。主ボタンを押せなくし、「やめる」でも閉じない
  pending: boolean;
  // 主ボタンの文
  submitLabel: string;
  // 名前が入力検査に通ったときだけ呼ぶ
  onSubmit: (values: ProjectFormValues) => void;
  // 名前が入力検査に落ちたときに呼ぶ。前に送った結果の誤りを消す
  onInvalid: () => void;
  onCancel: () => void;
};

// 作る・直すのモーダルの中身。名前と説明の欄、種類ごとの既定のテンプレートを2列に並べた欄、
// 右寄せの「やめる」と主ボタン（デザインの ProjectList.dc.html）。
// 欄の誤りは欄の下に、ほかの誤りは欄の上に Banner で出す。開いたら名前の欄へ移り、誤りは該当の欄へ戻す（ui.md）
export function ProjectForm({ initial, error, pending, submitLabel, onSubmit, onInvalid, onCancel }: ProjectFormProps) {
  const [values, setValues] = useState(initial);
  const [nameChecked, setNameChecked] = useState(false);
  const nameRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);
  const rootTemplateRef = useRef<HTMLSelectElement>(null);
  const deriveTemplateRef = useRef<HTMLSelectElement>(null);

  useEffect(() => {
    nameRef.current?.focus();
  }, []);

  const { field, fieldText, bannerText } = splitProjectError(error);
  const savedError = (target: typeof field) => (field === target ? fieldText : undefined);
  // 送る前の検査に落ちたときは、中核の答えより先に名前の欄の下に出す
  const nameError = nameChecked && !nameIsValid(values.name) ? nameRuleText : savedError("name");

  useEffect(() => {
    const refs = {
      name: nameRef,
      description: descriptionRef,
      defaultRootTemplate: rootTemplateRef,
      defaultDeriveTemplate: deriveTemplateRef,
    };
    if (field !== undefined) {
      refs[field].current?.focus();
    }
  }, [field]);

  const set = (key: keyof ProjectFormValues) => (value: string) => {
    setValues((prev) => ({ ...prev, [key]: value }));
  };

  const submit = (event: SyntheticEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!nameIsValid(values.name)) {
      setNameChecked(true);
      onInvalid();
      nameRef.current?.focus();
      return;
    }
    setNameChecked(false);
    onSubmit(values);
  };

  return (
    <form noValidate onSubmit={submit} className="flex flex-col gap-5">
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <TextField
        ref={nameRef}
        label="名前"
        value={values.name}
        error={nameError}
        onChange={(event) => {
          set("name")(event.target.value);
        }}
      />
      <TextField
        ref={descriptionRef}
        label="説明（任意）"
        value={values.description}
        error={savedError("description")}
        onChange={(event) => {
          set("description")(event.target.value);
        }}
      />
      <div className="grid grid-cols-2 gap-3">
        <ProjectTemplateField
          ref={rootTemplateRef}
          label="元の動画の既定のテンプレート"
          kind="root"
          value={values.defaultRootTemplateId}
          error={savedError("defaultRootTemplate")}
          onChange={set("defaultRootTemplateId")}
        />
        <ProjectTemplateField
          ref={deriveTemplateRef}
          label="派生の既定のテンプレート"
          kind="derive"
          value={values.defaultDeriveTemplateId}
          error={savedError("defaultDeriveTemplate")}
          onChange={set("defaultDeriveTemplateId")}
        />
      </div>
      <div className="flex justify-end gap-3">
        <Button variant="outline" disabled={pending} onClick={onCancel}>
          やめる
        </Button>
        <Button type="submit" pending={pending}>
          {submitLabel}
        </Button>
      </div>
    </form>
  );
}
