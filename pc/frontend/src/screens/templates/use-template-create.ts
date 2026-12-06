import { useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useCreateTemplateMutation, useUpdateDraftTemplateMutation } from "../../queries/template";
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

// テンプレートを作るモーダルの「作って編集する」。空の下書きを作り（op=create）、続けて名前を入れる（op=save_draft）。
// 一覧に同じ種類の名前の無い下書きがあれば、op=create をせずその行へ名前を入れて下書きを増やさない（版は一覧の値）。
// 一覧から探すので、名前を入れるのが落ちた後に閉じても、画面を離れて戻っても使い直す。成功したら Toast を出し、ID を返す
export function useTemplateCreate(templates: readonly TemplateResponse[], editedNames: ReadonlyMap<string, string>) {
  const [error, setError] = useState<unknown>(null);
  const create = useCreateTemplateMutation();
  const updateDraft = useUpdateDraftTemplateMutation();

  const run = async (kind: TemplateKind, name: string): Promise<string | null> => {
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
      setError(error_);
      return null;
    }
  };

  return {
    run,
    // 入力欄の下と Banner に分けた誤りの文
    errors: splitTemplateError(error),
    clearError: () => {
      setError(null);
    },
    pending: create.isPending || updateDraft.isPending,
  };
}
