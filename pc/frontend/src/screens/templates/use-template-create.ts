import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useCreateTemplateMutation, useUpdateDraftTemplateMutation } from "../../queries/template";
import { checkTemplateFields, isTemplateKind } from "./template-fields";
import type { TemplateKind } from "./template-fields";
import { splitTemplateError } from "./template-errors";

// 種類が同じで、保存した名前が空の下書きの、一覧の並びで最初の1つ。前に作って名前を入れられなかった下書きで、
// 編集の欄に保存していない変更があるものは使わない（使う人が書いている途中の行へ別の名前を入れない）
function findNamelessDraft(
  templates: readonly TemplateResponse[],
  kind: TemplateKind,
  editedNames: ReadonlyMap<string, string>,
): TemplateResponse | undefined {
  return templates.find((t) => t.kind === kind && t.state === "draft" && t.name === "" && !editedNames.has(t.id));
}

type TemplateCreateOptions = {
  // 開いたときに選んでおく種類
  initialKind: TemplateKind;
  // テンプレートの一覧。前に作って名前を入れられなかった下書きを探す
  templates: readonly TemplateResponse[];
  // 編集の欄に保存していない変更があるテンプレートの ID と欄の名前。その下書きには名前を入れない
  editedNames: ReadonlyMap<string, string>;
  // 名前まで入れて作り終えたときに、その ID と作った種類で呼ぶ。テンプレートの画面は両方を住所に入れる
  onCreated: (templateId: string, kind: TemplateKind) => void;
};

// テンプレートを作るモーダルの、種類と名前の欄と「作って編集する」。空の下書きを作り（op=create）、続けて名前を入れる
// （op=save_draft）。一覧に同じ種類の名前の無い下書きがあれば、op=create をせずその行へ名前を入れて下書きを増やさない
// （版は一覧の値）。一覧から探すので、名前を入れるのが落ちた後に閉じても、画面を離れて戻っても使い直す。
// 成功したら Toast を出して onCreated を呼ぶ。開いたときと、名前の誤りが出たときは名前の欄へ移る
export function useTemplateCreate({ initialKind, templates, editedNames, onCreated }: TemplateCreateOptions) {
  const [kind, setKind] = useState(initialKind);
  const [name, setName] = useState("");
  // 送る前の確かめで名前の誤りが見つかったか。見つかった後は、入力に合わせて誤りを出し直す
  const [checked, setChecked] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const nameInput = useRef<HTMLInputElement | null>(null);
  const create = useCreateTemplateMutation();
  const updateDraft = useUpdateDraftTemplateMutation();
  // 入力欄の下と Banner に分けた誤りの文
  const errors = splitTemplateError(error);

  // 名前の欄に付ける ref。開いたときに名前の欄へ移すのは、dialog の showModal に任せる（autofocus の欄へ移す）。
  // 閉じた dialog の中の欄はまだフォーカスできないので、欄が付いたときに focus を呼んでも効かない
  const nameRef = (element: HTMLInputElement | null) => {
    nameInput.current = element;
    if (element !== null) {
      element.setAttribute("autofocus", "");
    }
  };

  const ruleError = checkTemplateFields({ name, description: "", lengthLabel: "", body: "" }).name;

  const run = async (): Promise<string | null> => {
    setError(null);
    try {
      const draft = findNamelessDraft(templates, kind, editedNames);
      let target = draft === undefined ? null : { templateId: draft.id, revision: draft.revision };
      if (target === null) {
        const created = await create.mutateAsync({ kind });
        if (created === null) {
          return null;
        }
        target = { templateId: created.templateId, revision: created.revision };
      }
      const res = await updateDraft.mutateAsync({
        templateId: target.templateId,
        name,
        description: "",
        lengthLabel: "",
        body: "",
        expectedRevision: target.revision,
      });
      if (res === null) {
        return null;
      }
      // 文はデザインの「「<名前>」を作りました。指示文を書いて保存してください。」
      showToast({ message: `「${name.trim()}」を作りました。指示文を書いて保存してください。` });
      return res.templateId;
    } catch (error_) {
      // 中核が名前の誤りを返したら、名前の欄へ戻す。移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから移す
      flushSync(() => {
        setError(error_);
      });
      if (splitTemplateError(error_).name !== undefined) {
        nameInput.current?.focus();
      }
      return null;
    }
  };

  const submit = async () => {
    // 名前が無いまま空の下書きを作らないよう、送る前に確かめる
    if (ruleError !== undefined) {
      flushSync(() => {
        setChecked(true);
        setError(null);
      });
      nameInput.current?.focus();
      return;
    }
    setChecked(false);
    const templateId = await run();
    if (templateId !== null) {
      onCreated(templateId, kind);
    }
  };

  return {
    kind,
    changeKind: (next: string) => {
      if (isTemplateKind(next)) {
        setKind(next);
      }
    },
    name,
    changeName: setName,
    nameRef,
    nameError: checked && ruleError !== undefined ? ruleError : errors.name,
    banner: errors.banner,
    submit,
    pending: create.isPending || updateDraft.isPending,
  };
}
