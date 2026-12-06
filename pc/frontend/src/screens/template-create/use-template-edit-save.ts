import { useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import type { UpdateTemplateRequest } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useUpdateDraftTemplateMutation, useUpdateTemplateMutation } from "../../queries/template";
import { splitTemplateError } from "./template-errors";

// テンプレートを直す画面の保存。asDraft なら検査なしで下書きのまま保存し（op=save_draft）、そうでなければ検査して保存済みにする
// （op=save）。成功したら Toast を出し、保存後の状態を返す。保存の答えで一覧を読み直すと版が変わって欄を作り直すので、誤りは欄の外で持つ
export function useTemplateEditSave() {
  const [error, setError] = useState<unknown>(null);
  const update = useUpdateTemplateMutation();
  const updateDraft = useUpdateDraftTemplateMutation();

  const save = async (request: UpdateTemplateRequest, asDraft: boolean): Promise<string | null> => {
    setError(null);
    try {
      const res = asDraft ? await updateDraft.mutateAsync(request) : await update.mutateAsync(request);
      if (res === null) {
        return null;
      }
      showToast({ message: res.state === "draft" ? "下書きを保存しました" : "保存しました" });
      return res.state;
    } catch (error_) {
      setError(error_);
      return null;
    }
  };

  return {
    save,
    // 入力欄の下と Banner に分けた誤りの文
    errors: splitTemplateError(error),
    clearError: () => {
      setError(null);
    },
    pending: update.isPending || updateDraft.isPending,
  };
}

export type TemplateEditSave = ReturnType<typeof useTemplateEditSave>;
