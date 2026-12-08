import { useState } from "react";
import { flushSync } from "react-dom";
import { useNavigate } from "@tanstack/react-router";
import { showToast } from "@learning-tree/ui/components/toast";
import { useCreateProjectMutation } from "../../queries/project";
import { splitProjectError, templateIdOrNull, voiceOrNull } from "./project-fields";
import type { ProjectField, ProjectFormValues } from "./project-fields";

// プロジェクトを作るモーダルの判断。作ったら知らせて、そのプロジェクトの画面（マップ）を開く（ui.md）。
// 失敗したら誤りを描いてから、欄の誤りならその欄を返す（欄へ戻すのは use-project-form）
export function useProjectCreate() {
  const mutation = useCreateProjectMutation();
  const navigate = useNavigate();
  const [error, setError] = useState<unknown>(null);

  const submit = async ({
    name,
    description,
    defaultRootTemplateId,
    defaultDeriveTemplateId,
    voice,
  }: ProjectFormValues): Promise<ProjectField | undefined> => {
    setError(null);
    try {
      const res = await mutation.mutateAsync({
        name,
        description,
        defaultRootTemplateId: templateIdOrNull(defaultRootTemplateId),
        defaultDeriveTemplateId: templateIdOrNull(defaultDeriveTemplateId),
        voice: voiceOrNull(voice),
      });
      if (res !== null) {
        // 文はデザインの「「<名前>」を作りました。マップで「動画を作る」から始められます」
        showToast({ message: `「${name.trim()}」を作りました。マップで「動画を作る」から始められます` });
        void navigate({ to: "/projects/$projectId", params: { projectId: res.projectId } });
      }
      return undefined;
    } catch (error_) {
      flushSync(() => {
        setError(error_);
      });
      return splitProjectError(error_).field;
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
