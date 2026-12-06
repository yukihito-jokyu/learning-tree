import { useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import {
  useCreateTemplateMutation,
  useUpdateDraftTemplateMutation,
  useUpdateTemplateMutation,
} from "../../queries/template";
import type { TemplateKind } from "./template-fields";
import { splitTemplateError } from "./template-errors";

// 保存した下書きの ID と版と、中身（名前・説明・長さ・指示文）を入れたか。初めの保存で空の下書きを作ってから入れる
type SavedDraft = { templateId: string; revision: number; filled: boolean };

// 保存したテンプレートの ID と、保存後の状態（draft か saved）
type SavedTemplate = { templateId: string; state: string };

export type TemplateInput = {
  kind: TemplateKind;
  name: string;
  description: string;
  lengthLabel: string;
  body: string;
};

// テンプレートを作る画面の保存。初めて保存するときに空の下書きを作り（op=create）、続けて中身を保存する。
// asDraft なら検査なしで保存し（op=save_draft）、そうでなければ検査して保存済みにする（op=save）。成功したら Toast を出し、ID と保存後の状態を返す。
// 中身をまだ入れていない下書きへ op=save をするときは、先に op=save_draft で中身を入れる。差し込む項目の誤りで op=save が
// 落ちても、残る下書きは名前と中身を持つ。op=save_draft が文字数の誤りで落ちたら「入れていない」のまま覚え、次の保存でまた入れる。
// 2回目からは覚えた ID と版で同じ行へ保存し、下書きを増やさない
export function useTemplateSave() {
  const [draft, setDraft] = useState<SavedDraft | null>(null);
  const [error, setError] = useState<unknown>(null);
  const create = useCreateTemplateMutation();
  const update = useUpdateTemplateMutation();
  const updateDraft = useUpdateDraftTemplateMutation();

  const save = async (input: TemplateInput, asDraft: boolean): Promise<SavedTemplate | null> => {
    setError(null);
    try {
      const content = {
        name: input.name,
        description: input.description,
        lengthLabel: input.lengthLabel,
        body: input.body,
      };
      let target = draft;
      if (target === null) {
        const created = await create.mutateAsync({ kind: input.kind });
        if (created === null) {
          return null;
        }
        target = { templateId: created.templateId, revision: created.revision, filled: false };
        setDraft(target);
      }
      if (!asDraft && !target.filled) {
        const filled = await updateDraft.mutateAsync({
          templateId: target.templateId,
          ...content,
          expectedRevision: target.revision,
        });
        if (filled === null) {
          return null;
        }
        target = { templateId: filled.templateId, revision: filled.revision, filled: true };
        setDraft(target);
      }
      const request = { templateId: target.templateId, ...content, expectedRevision: target.revision };
      const res = asDraft ? await updateDraft.mutateAsync(request) : await update.mutateAsync(request);
      if (res === null) {
        return null;
      }
      setDraft({ templateId: res.templateId, revision: res.revision, filled: true });
      // 文はデザインの「「<名前>」を保存しました」。下書きはデザインに文が無いので設計書の動詞の過去の形
      showToast({ message: res.state === "draft" ? "下書きを保存しました" : `「${input.name.trim()}」を保存しました` });
      return { templateId: res.templateId, state: res.state };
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
