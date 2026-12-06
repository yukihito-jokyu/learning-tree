import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import type {
  TemplateResponse,
  UpdateTemplateRequest,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  templateKeys,
  useDuplicateTemplateMutation,
  useUpdateDraftTemplateMutation,
  useUpdateTemplateMutation,
} from "../../queries/template";
import { splitTemplateError } from "./template-errors";

// テンプレートを直す画面の保存と複製。asDraft なら検査なしで下書きのまま保存し（op=save_draft）、そうでなければ検査して保存済みにする
// （op=save）。成功したら Toast を出し、保存後の状態を返す。保存の答えで一覧を読み直すと版が変わって欄を作り直すので、誤りは欄の外で持つ
export function useTemplateEditSave() {
  const [error, setError] = useState<unknown>(null);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const update = useUpdateTemplateMutation();
  const updateDraft = useUpdateDraftTemplateMutation();
  const copy = useDuplicateTemplateMutation();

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

  // 保存してある中身を写した下書きを作り（op=duplicate）、デザインの「テンプレート」の「複製する」のとおり、写しを開いて
  // 「「<写しの名前>」を作りました」と知らせる。写しの名前は、答えの後に読み直した一覧から引く
  const duplicate = async (templateId: string) => {
    setError(null);
    try {
      const res = await copy.mutateAsync({ templateId });
      if (res === null) {
        return;
      }
      const name = queryClient
        .getQueryData<TemplateResponse[]>(templateKeys.list())
        ?.find((t) => t.id === res.templateId)?.name;
      showToast({ message: name === undefined ? "複製しました" : `「${name}」を作りました` });
      void navigate({ to: "/templates/$templateId/edit", params: { templateId: res.templateId } });
    } catch (error_) {
      setError(error_);
    }
  };

  return {
    save,
    duplicate,
    // 入力欄の下と Banner に分けた誤りの文
    errors: splitTemplateError(error),
    clearError: () => {
      setError(null);
    },
    pending: update.isPending || updateDraft.isPending,
    duplicating: copy.isPending,
  };
}

export type TemplateEditSave = ReturnType<typeof useTemplateEditSave>;
