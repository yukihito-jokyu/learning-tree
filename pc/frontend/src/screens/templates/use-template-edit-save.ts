import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type {
  TemplateResponse,
  UpdateTemplateRequest,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode } from "../../error-messages";
import {
  templateKeys,
  useDuplicateTemplateMutation,
  useUpdateDraftTemplateMutation,
  useUpdateTemplateMutation,
} from "../../queries/template";
import { errorField, splitTemplateError } from "./template-errors";
import type { TemplateField } from "./template-fields";

// 保存の結果。draft と saved は保存後の状態。conflict は版が合わなかった（読み直した新しい内容で欄を作り直す）
export type TemplateSaveOutcome = "draft" | "saved" | "conflict" | "failed";

// 保存の結果と、誤りを出した欄（呼び手がその欄へ移る）。欄の誤りでなければ field は undefined
export type TemplateSaveResult = { outcome: TemplateSaveOutcome; field: TemplateField | undefined };

// テンプレートの画面の保存と複製。asDraft なら検査なしで下書きのまま保存し（op=save_draft）、そうでなければ検査して保存済みにする
// （op=save）。成功したら Toast を出す。保存の答えで一覧を読み直す。誤りは選んでいるテンプレートが変わるまで持つ
// （一覧で選び直す・種類を変える・作る・複製する・削除する）
export function useTemplateEditSave(selectedId: string | undefined) {
  const [error, setError] = useState<unknown>(null);
  const [shownId, setShownId] = useState(selectedId);
  if (shownId !== selectedId) {
    setShownId(selectedId);
    setError(null);
  }
  const queryClient = useQueryClient();
  const update = useUpdateTemplateMutation();
  const updateDraft = useUpdateDraftTemplateMutation();
  const copy = useDuplicateTemplateMutation();

  const save = async (request: UpdateTemplateRequest, asDraft: boolean): Promise<TemplateSaveResult> => {
    setError(null);
    try {
      const res = asDraft ? await updateDraft.mutateAsync(request) : await update.mutateAsync(request);
      if (res === null) {
        return { outcome: "failed", field: undefined };
      }
      // 文はデザインの「「<名前>」を保存しました」。下書きはデザインに文が無いので設計書の動詞の過去の形
      showToast({
        message: res.state === "draft" ? "下書きを保存しました" : `「${request.name.trim()}」を保存しました`,
      });
      return { outcome: res.state === "draft" ? "draft" : "saved", field: undefined };
    } catch (error_) {
      // 呼び手が誤りの欄へ移ったときに欄へ誤りの文が結ばれているよう、返す前に誤りを描く
      flushSync(() => {
        setError(error_);
      });
      return {
        outcome: errorCode(error_) === "REVISION_CONFLICT" ? "conflict" : "failed",
        field: errorField(splitTemplateError(error_)),
      };
    }
  };

  // 保存してある中身を写した下書きを作り（op=duplicate）、デザインのとおり「「<写しの名前>」を作りました」と知らせて写しの ID を返す。
  // 写しの名前は、答えの後に読み直した一覧から引く
  const duplicate = async (templateId: string): Promise<string | null> => {
    setError(null);
    try {
      const res = await copy.mutateAsync({ templateId });
      if (res === null) {
        return null;
      }
      const name = queryClient
        .getQueryData<TemplateResponse[]>(templateKeys.list())
        ?.find((t) => t.id === res.templateId)?.name;
      showToast({ message: name === undefined ? "複製しました" : `「${name}」を作りました` });
      return res.templateId;
    } catch (error_) {
      setError(error_);
      return null;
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
