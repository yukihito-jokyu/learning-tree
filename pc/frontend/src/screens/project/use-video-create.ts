import { useState } from "react";
import { flushSync } from "react-dom";
import { useNavigate } from "@tanstack/react-router";
import { showToast } from "@learning-tree/ui/components/toast";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useCreateRequestMutation } from "../../queries/request";
import { splitVideoCreateError } from "./video-create-fields";
import type { VideoCreateField } from "./video-create-fields";
import type { VideoCreateValues } from "./use-video-create-form";

// 動画を作るモーダルの判断。頼むと作成キューに入れたことを Toast で示し（ui.md）、Toast の「キューを見る」で
// 作成キューの画面へ移れるようにして閉じる。失敗したら誤りを描いてから、欄の誤りならその欄を返す（欄へ戻すのは use-video-create-form）
export function useVideoCreate(project: ProjectResponse, onClose: () => void) {
  const mutation = useCreateRequestMutation();
  const navigate = useNavigate();
  const [error, setError] = useState<unknown>(null);

  const submit = async (values: VideoCreateValues): Promise<VideoCreateField | undefined> => {
    setError(null);
    try {
      // 派生と指示での手直しの項目は使わないので空にする
      await mutation.mutateAsync({
        kind: "root",
        projectId: project.id,
        ...values,
        parentVideoId: "",
        cutTimeMs: null,
        term: "",
        videoId: "",
        instruction: "",
      });
      showToast({
        message: `「${values.title.trim()}」を作成キューに入れました`,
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
      flushSync(() => {
        setError(error_);
      });
      return splitVideoCreateError(error_).field;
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
