import { useState } from "react";
import {
  useCreateTemplateMutation,
  useUpdateDraftTemplateMutation,
  useUpdateTemplateMutation,
} from "../../queries/template";
import type { TemplateKind } from "../../template-fields";
import { splitTemplateError } from "./template-errors";

// 保存した下書きの ID と版。初めの保存で空の下書きを作ってから入れる
type SavedDraft = { templateId: string; revision: number };

export type TemplateInput = {
  kind: TemplateKind;
  name: string;
  description: string;
  lengthLabel: string;
  body: string;
};

// テンプレートを作る画面の保存。初めて保存するときに空の下書きを作り（op=create）、続けて中身を保存する。
// asDraft なら検査なしで保存し（op=save_draft）、そうでなければ検査して保存済みにする（op=save）。成功したら保存後の状態を返す
export function useTemplateSave() {
  const [draft, setDraft] = useState<SavedDraft | null>(null);
  const [error, setError] = useState<unknown>(null);
  const create = useCreateTemplateMutation();
  const update = useUpdateTemplateMutation();
  const updateDraft = useUpdateDraftTemplateMutation();

  const save = async (input: TemplateInput, asDraft: boolean): Promise<string | null> => {
    setError(null);
    try {
      let target = draft;
      if (target === null) {
        const created = await create.mutateAsync({ kind: input.kind });
        if (created === null) {
          return null;
        }
        target = { templateId: created.templateId, revision: created.revision };
        setDraft(target);
      }
      const request = {
        templateId: target.templateId,
        name: input.name,
        description: input.description,
        lengthLabel: input.lengthLabel,
        body: input.body,
        expectedRevision: target.revision,
      };
      const res = asDraft ? await updateDraft.mutateAsync(request) : await update.mutateAsync(request);
      if (res === null) {
        return null;
      }
      setDraft({ templateId: res.templateId, revision: res.revision });
      return res.state;
    } catch (error_) {
      setError(error_);
      return null;
    }
  };

  return {
    save,
    // 下書きを作った後は種類を変えられない
    created: draft !== null,
    // 入力欄の下と Banner に分けた誤りの文
    errors: splitTemplateError(error),
    clearError: () => {
      setError(null);
    },
    pending: create.isPending || update.isPending || updateDraft.isPending,
  };
}
