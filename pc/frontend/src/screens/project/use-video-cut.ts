import { useState } from "react";
import { flushSync } from "react-dom";
import { useNavigate } from "@tanstack/react-router";
import { showToast } from "@learning-tree/ui/components/toast";
import { useCreateRequestMutation } from "../../queries/request";
import { parentChanged, splitVideoCutError } from "./video-cut-fields";
import type { VideoCutField } from "./video-cut-fields";
import type { VideoCutValues } from "./use-video-cut-form";

// 切り出し元。ready の動画の ID と長さ
export type CutParent = { projectId: string; videoId: string; durationMs: number };

// モーダルを閉じるときに呼ぶもの。onParentChanged は、切り出し元が変わっていて頼めずに閉じるときに、onClose の代わりに呼ぶ
export type VideoCutClose = { onClose: () => void; onParentChanged: () => void };

// ここから切り出すモーダルの判断。頼むと作成キューに入れたことを Toast で示し（ui.md）、Toast の「キューを見る」で
// 作成キューの画面へ移れるようにして閉じる。切り出し元が変わっていたら閉じ、「切り出し元が変わりました」を示すのは
// 呼ぶ側に任せる（Toast は完了を知らせるものなので使わない）。
// ほかの失敗は誤りを描いてから、欄の誤りならその欄を返す（欄へ戻すのは use-video-cut-form）
export function useVideoCut(parent: CutParent, { onClose, onParentChanged }: VideoCutClose) {
  const mutation = useCreateRequestMutation();
  const navigate = useNavigate();
  const [error, setError] = useState<unknown>(null);

  const submit = async (values: VideoCutValues): Promise<VideoCutField | undefined> => {
    setError(null);
    try {
      await mutation.mutateAsync({
        kind: "derive",
        projectId: parent.projectId,
        templateId: values.templateId,
        title: "",
        description: "",
        parentVideoId: parent.videoId,
        cutTimeMs: values.cutTimeMs,
        term: values.term,
        videoId: "",
        instruction: "",
        agent: values.agent,
        model: values.model,
      });
      showToast({
        message: `「${values.term.trim()}」の派生を作成キューに入れました`,
        action: {
          label: "キューを見る",
          onClick: () => {
            void navigate({ to: "/queue" });
          },
        },
      });
      onClose();
      return undefined;
    } catch (error_) {
      if (parentChanged(error_)) {
        onParentChanged();
        return undefined;
      }
      flushSync(() => {
        setError(error_);
      });
      return splitVideoCutError(error_).field;
    }
  };

  return {
    error,
    pending: mutation.isPending,
    submit,
    clearError: () => {
      setError(null);
    },
  };
}
