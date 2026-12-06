import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { editorStatus } from "./editor-status";
import { checkPlaceholders, checkTemplateFields, templateFields } from "./template-fields";
import type { TemplateField, TemplateKind } from "./template-fields";
import type { TemplateEditSave } from "./use-template-edit-save";

export type TemplateContent = Record<TemplateField, string>;

export type TemplateFormOptions = {
  template: TemplateResponse;
  kind: TemplateKind;
  // 今の欄の値（保存していない変更があればそれ）
  content: TemplateContent;
  dirty: boolean;
  // 保存と複製。誤りは欄を作り直しても残るよう、呼び手が欄の外で持つ
  editor: TemplateEditSave;
  onChange: (content: TemplateContent) => void;
  // 保存していない変更を捨てて、保存してある中身に戻す
  onDiscard: () => void;
  onDuplicated: (templateId: string) => void;
};

// テンプレートの画面の編集の区画の判断。名前・説明・長さ・指示文の欄の誤りと送る前の確かめと「差し込む」、保存・下書きの保存・
// 複製・変更の取り消し。値は呼び手が持つ。中核の答えの誤りはその欄へ戻す。
// 「保存する」は検査して保存済みにする。必ず入れる項目がそろわない・差し込めない名前がある・名前が空・直すことが無いときは
// 押せない。「下書きを保存する」は検査なしで保存する（設計書の op=save_draft は draft だけ）。保存したら保存した中身に、
// 版が合わなければ読み直した新しい内容に、欄を作り直す。「複製する」は保存してある中身を写した下書きを作って写しを選ぶ
export function useTemplateForm({
  template,
  kind,
  content,
  dirty,
  editor,
  onChange,
  onDiscard,
  onDuplicated,
}: TemplateFormOptions) {
  const { errors, clearError } = editor;
  // 送る前の確かめで誤りが見つかったか。見つかった後は、入力に合わせて誤りを出し直す
  const [checked, setChecked] = useState(false);
  // 指示文の欄の書いている位置。まだ触っていなければ文の最後
  const [caret, setCaret] = useState<number | null>(null);
  const nameRef = useRef<HTMLInputElement>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);
  const lengthLabelRef = useRef<HTMLInputElement>(null);
  const bodyRef = useRef<HTMLTextAreaElement>(null);
  const refs = { name: nameRef, description: descriptionRef, lengthLabel: lengthLabelRef, body: bodyRef };

  const fieldErrors = checkTemplateFields(content);
  // 差し込む項目の確かめ（必ず入れる項目の印・「入っています」・保存できるか）
  const placeholderCheck = checkPlaceholders(kind, content.body);
  const shown: Partial<Record<TemplateField, string>> = { ...errors, ...(checked ? fieldErrors : {}) };
  const status = editorStatus(template, content, dirty, placeholderCheck);
  const isDraft = template.state === "draft";
  const canSave = (dirty || isDraft) && status.tone !== "error";

  // 送ってよいかを返す。誤りがあれば欄の下に出し、最初の誤りの欄へ移る
  const check = (): boolean => {
    const invalid = templateFields.find((field) => fieldErrors[field] !== undefined);
    if (invalid !== undefined) {
      // 移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから移す
      flushSync(() => {
        setChecked(true);
        clearError();
      });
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

  const save = async (asDraft: boolean) => {
    if (!check()) {
      return;
    }
    const { outcome, field } = await editor.save(
      { templateId: template.id, ...content, expectedRevision: template.revision },
      asDraft,
    );
    if (outcome !== "failed") {
      onDiscard();
    }
    // 中核の答えの誤りは該当の欄へ戻す（誤りは editor.save が描いてから返す）
    if (field !== undefined) {
      refs[field].current?.focus();
    }
  };

  const duplicate = async () => {
    const id = await editor.duplicate(template.id);
    if (id !== null) {
      onDuplicated(id);
    }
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
    placeholderCheck,
    status,
    isDraft,
    canSave,
    banner: errors.banner,
    pending: editor.pending,
    duplicating: editor.duplicating,
    // 「保存する」（フォームの送信）。押せないときは何もしない
    submit: () => {
      if (canSave) {
        void save(false);
      }
    },
    saveDraft: () => {
      void save(true);
    },
    duplicate: () => {
      void duplicate();
    },
    discard: () => {
      clearError();
      onDiscard();
    },
  };
}

export type TemplateForm = ReturnType<typeof useTemplateForm>;
