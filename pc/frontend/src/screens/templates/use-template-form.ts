import { useEffect, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { checkPlaceholders, checkTemplateFields, templateFields } from "./template-fields";
import type { TemplateField, TemplateKind } from "./template-fields";
import type { TemplateErrors } from "./template-errors";

export type TemplateContent = Record<TemplateField, string>;

type TemplateFormOptions = {
  kind: TemplateKind;
  content: TemplateContent;
  onChange: (content: TemplateContent) => void;
  errors: TemplateErrors;
  clearError: () => void;
  // 開いたら名前の欄へ移るか（作る画面だけ）
  autoFocus: boolean;
};

// 作る画面とテンプレートの画面の、名前・説明・長さ・指示文の欄の誤りと送る前の確かめと「差し込む」。値は呼び手が持つ。
// 中核の答えの誤りはその欄へ戻す
export function useTemplateForm({ kind, content, onChange, errors, clearError, autoFocus }: TemplateFormOptions) {
  // 送る前の確かめで誤りが見つかったか。見つかった後は、入力に合わせて誤りを出し直す
  const [checked, setChecked] = useState(false);
  // 指示文の欄の書いている位置。まだ触っていなければ文の最後
  const [caret, setCaret] = useState<number | null>(null);
  const nameRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);
  const lengthLabelRef = useRef<HTMLInputElement>(null);
  const bodyRef = useRef<HTMLTextAreaElement>(null);
  const refs = { name: nameRef, description: descriptionRef, lengthLabel: lengthLabelRef, body: bodyRef };

  useEffect(() => {
    if (autoFocus) {
      nameRef.current?.focus();
    }
  }, [autoFocus]);

  const fieldErrors = checkTemplateFields(content);
  // 差し込む項目の確かめ（必ず入れる項目の印・「入っています」・保存できるか）
  const placeholderCheck = checkPlaceholders(kind, content.body);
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
    onChange({ ...content, [field]: value });
  };

  // 書いている位置に {名前} を入れ、指示文の欄の入れた直後へ戻す（ui.md）
  const insert = (name: string) => {
    const text = `{${name}}`;
    // 指示文の欄をまだ触っていなければ、表示（「文の最後」）のとおり最後に入れる
    const start = caret === null ? content.body.length : (bodyRef.current?.selectionStart ?? content.body.length);
    const end = caret === null ? start : (bodyRef.current?.selectionEnd ?? start);
    // 欄に新しい文が入ってから書く位置を決めるため、すぐに描き直す
    flushSync(() => {
      change("body", content.body.slice(0, start) + text + content.body.slice(end));
    });
    const next = start + text.length;
    bodyRef.current?.focus();
    bodyRef.current?.setSelectionRange(next, next);
    setCaret(next);
  };

  // 指示文の欄で書く位置が動いたら覚える
  const trackCaret = () => {
    setCaret(bodyRef.current?.selectionStart ?? null);
  };

  return {
    kind,
    content,
    change,
    insert,
    caret,
    trackCaret,
    nameRef,
    descriptionRef,
    lengthLabelRef,
    bodyRef,
    shown,
    check,
    placeholderCheck,
  };
}

export type TemplateForm = ReturnType<typeof useTemplateForm>;
