import { useEffect, useRef, useState } from "react";
import type { SyntheticEvent } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { TextField } from "@learning-tree/ui/components/text-field";
import { nameIsValid, nameRuleText, splitProjectError } from "./project-fields";

type ProjectFormProps = {
  // 欄の初めの値
  name: string;
  description: string;
  // 送った結果の誤り。無ければ null
  error: unknown;
  // 送っている間。主ボタンを押せなくし、「やめる」でも閉じない
  pending: boolean;
  // 主ボタンの文
  submitLabel: string;
  // 名前が入力検査に通ったときだけ呼ぶ
  onSubmit: (name: string, description: string) => void;
  // 名前が入力検査に落ちたときに呼ぶ。前に送った結果の誤りを消す
  onInvalid: () => void;
  onCancel: () => void;
};

// 作る・直すのモーダルの中身。名前と説明の欄と、右寄せの「やめる」と主ボタン（デザインの ProjectList.dc.html）。
// 欄の誤りは欄の下に、ほかの誤りは欄の上に Banner で出す。開いたら名前の欄へ移り、誤りは該当の欄へ戻す（ui.md）
export function ProjectForm({
  name: initialName,
  description: initialDescription,
  error,
  pending,
  submitLabel,
  onSubmit,
  onInvalid,
  onCancel,
}: ProjectFormProps) {
  const [name, setName] = useState(initialName);
  const [description, setDescription] = useState(initialDescription);
  const [nameChecked, setNameChecked] = useState(false);
  const nameRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    nameRef.current?.focus();
  }, []);

  const { nameError: savedNameError, descriptionError, bannerText } = splitProjectError(error);
  // 送る前の検査に落ちたときは、中核の答えより先に名前の欄の下に出す
  const nameError = nameChecked && !nameIsValid(name) ? nameRuleText : savedNameError;

  useEffect(() => {
    if (savedNameError !== undefined) {
      nameRef.current?.focus();
    } else if (descriptionError !== undefined) {
      descriptionRef.current?.focus();
    }
  }, [savedNameError, descriptionError]);

  const submit = (event: SyntheticEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!nameIsValid(name)) {
      setNameChecked(true);
      onInvalid();
      nameRef.current?.focus();
      return;
    }
    setNameChecked(false);
    onSubmit(name, description);
  };

  return (
    <form noValidate onSubmit={submit} className="flex flex-col gap-5">
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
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
        label="説明（任意）"
        value={description}
        error={descriptionError}
        onChange={(event) => {
          setDescription(event.target.value);
        }}
      />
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
