import { useCallback, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { nameIsValid, nameRuleText, splitProjectError } from "./project-fields";
import type { ProjectField, ProjectFormValues } from "./project-fields";

export type ProjectFormOptions = {
  // 欄の初めの値。既定のテンプレートの空は選んでいない
  initial: ProjectFormValues;
  // 送った結果の誤り。無ければ null
  error: unknown;
  // 名前が入力検査に通ったときだけ呼ぶ。中核が欄の誤りを返したら、誤りを描いてからその欄を返す。ほかは undefined
  onSubmit: (values: ProjectFormValues) => Promise<ProjectField | undefined>;
  // 名前が入力検査に落ちたときに呼ぶ。前に送った結果の誤りを消す
  onInvalid: () => void;
};

// 作る・直すのモーダルの中身の判断。欄の値、送る前の名前の検査、誤りを欄の下と Banner に分けること、フォーカスの行き先を持つ。
// 開いたら名前の欄へ移り、誤りは該当の欄へ戻す（ui.md）
export function useProjectForm({ initial, error, onSubmit, onInvalid }: ProjectFormOptions) {
  const [values, setValues] = useState(initial);
  const [nameChecked, setNameChecked] = useState(false);
  const nameInput = useRef<HTMLInputElement | null>(null);
  const descriptionRef = useRef<HTMLInputElement>(null);
  const rootTemplateRef = useRef<HTMLSelectElement>(null);
  const deriveTemplateRef = useRef<HTMLSelectElement>(null);

  // 名前の欄に付ける ref。開いたときに名前の欄へ移すのは、dialog の showModal に任せる（autofocus の欄へ移す）。
  // 閉じた dialog の中の欄はまだフォーカスできないので、欄が付いたときに focus を呼んでも効かない。
  // 開いている dialog の中で作り直したとき（直すモーダルで、読み直した新しい版で欄を作り直したとき）は、showModal が
  // 呼ばれないので、ここで移す。同じ関数のままにして、描き直すたびにフォーカスを奪わないようにする
  const nameRef = useCallback((element: HTMLInputElement | null) => {
    nameInput.current = element;
    if (element === null) {
      return;
    }
    if (element.closest("dialog")?.open === true) {
      element.focus();
    } else {
      element.setAttribute("autofocus", "");
    }
  }, []);

  const { field, fieldText, bannerText } = splitProjectError(error);
  const savedError = (target: ProjectField) => (field === target ? fieldText : undefined);

  const change = (key: keyof ProjectFormValues) => (value: string) => {
    setValues((prev) => ({ ...prev, [key]: value }));
  };

  // 送る。form の既定の送信を止めるのは部品
  const submit = async () => {
    if (!nameIsValid(values.name)) {
      // 移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから移す
      flushSync(() => {
        setNameChecked(true);
        onInvalid();
      });
      nameInput.current?.focus();
      return;
    }
    setNameChecked(false);
    const failed = await onSubmit(values);
    const refs = {
      name: nameInput,
      description: descriptionRef,
      defaultRootTemplate: rootTemplateRef,
      defaultDeriveTemplate: deriveTemplateRef,
    };
    if (failed !== undefined) {
      refs[failed].current?.focus();
    }
  };

  return {
    values,
    change,
    nameRef,
    descriptionRef,
    rootTemplateRef,
    deriveTemplateRef,
    // 送る前の検査に落ちたときは、中核の答えより先に名前の欄の下に出す
    nameError: nameChecked && !nameIsValid(values.name) ? nameRuleText : savedError("name"),
    descriptionError: savedError("description"),
    rootTemplateError: savedError("defaultRootTemplate"),
    deriveTemplateError: savedError("defaultDeriveTemplate"),
    bannerText,
    submit,
  };
}
