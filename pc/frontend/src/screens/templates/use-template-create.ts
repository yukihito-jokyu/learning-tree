import { useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import { useCreateTemplateMutation, useUpdateDraftTemplateMutation } from "../../queries/template";
import type { TemplateKind } from "./template-fields";
import { splitTemplateError } from "./template-errors";

// 作った空の下書きの ID と版
type CreatedDraft = { templateId: string; revision: number };

// テンプレートを作るモーダルの「作って編集する」。空の下書きを作り（op=create）、続けて名前を入れる（op=save_draft）。
// 名前を入れるのが落ちたら、作った下書きを覚えておき、次は同じ行へ名前を入れて下書きを増やさない。成功したら Toast を出し、ID を返す
export function useTemplateCreate() {
  const [draft, setDraft] = useState<CreatedDraft | null>(null);
  const [error, setError] = useState<unknown>(null);
  const create = useCreateTemplateMutation();
  const updateDraft = useUpdateDraftTemplateMutation();

  const run = async (kind: TemplateKind, name: string): Promise<string | null> => {
    setError(null);
    try {
      let target = draft;
      if (target === null) {
        const created = await create.mutateAsync({ kind });
        if (created === null) {
          return null;
        }
        target = { templateId: created.templateId, revision: created.revision };
        setDraft(target);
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
    // 下書きを作った後は種類を変えられない（中核は op=create でだけ種類を受ける）
    created: draft !== null,
    // 入力欄の下と Banner に分けた誤りの文
    errors: splitTemplateError(error),
    clearError: () => {
      setError(null);
    },
    pending: create.isPending || updateDraft.isPending,
  };
}
