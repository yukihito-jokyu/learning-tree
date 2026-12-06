import { useEffect, useRef, useState } from "react";
import { checkTemplateFields, templateFields } from "../../template-fields";
import type { TemplateField } from "../../template-fields";
import type { TemplateErrors } from "./template-errors";

export type TemplateContent = Record<TemplateField, string>;

// 作る画面と直す画面の、名前・説明・長さ・指示文の欄の値と、欄の下に出す誤りと、送る前の確かめ。
// 開いたら名前の欄へ移り、中核の答えの誤りはその欄へ戻す
export function useTemplateForm(initial: TemplateContent, errors: TemplateErrors, clearError: () => void) {
  const [content, setContent] = useState(initial);
  // 送る前の確かめで誤りが見つかったか。見つかった後は、入力に合わせて誤りを出し直す
  const [checked, setChecked] = useState(false);
  const nameRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);
  const lengthLabelRef = useRef<HTMLInputElement>(null);
  const bodyRef = useRef<HTMLTextAreaElement>(null);
  const refs = { name: nameRef, description: descriptionRef, lengthLabel: lengthLabelRef, body: bodyRef };

  useEffect(() => {
    nameRef.current?.focus();
  }, []);

  const fieldErrors = checkTemplateFields(content);
  const shown: Partial<Record<TemplateField, string>> = { ...errors, ...(checked ? fieldErrors : {}) };

  // 誤りは該当の欄へ戻す
  useEffect(() => {
    const pairs = [
      [errors.name, nameRef],
      [errors.description, descriptionRef],
      [errors.lengthLabel, lengthLabelRef],
      [errors.body, bodyRef],
    ] as const;
    pairs.find(([fieldError]) => fieldError !== undefined)?.[1].current?.focus();
  }, [errors.name, errors.description, errors.lengthLabel, errors.body]);

  // 送ってよいかを返す。誤りがあれば欄の下に出し、最初の誤りの欄へ移る
  const check = (): boolean => {
    const invalid = templateFields.find((field) => fieldErrors[field] !== undefined);
    if (invalid !== undefined) {
      setChecked(true);
      clearError();
      refs[invalid].current?.focus();
      return false;
    }
    setChecked(false);
    return true;
  };

  const change = (field: TemplateField, value: string) => {
    setContent((prev) => ({ ...prev, [field]: value }));
  };

  return { content, change, nameRef, descriptionRef, lengthLabelRef, bodyRef, shown, check };
}

export type TemplateForm = ReturnType<typeof useTemplateForm>;
