import { useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useUpdateProjectMutation } from "../../queries/project";
import { splitProjectError, templateIdOrNull } from "./project-fields";
import type { ProjectField, ProjectFormValues } from "./project-fields";

// プロジェクトを直すモーダルの判断。開いたときの版で直し、保存できたら知らせて閉じる。
// 誤りはこのモーダルで持ち、REVISION_CONFLICT で欄を作り直しても Banner を出し続ける。
// 失敗したら誤りを描いてから、欄の誤りならその欄を返す（欄へ戻すのは use-project-form）
export function useProjectEdit(project: ProjectResponse, onClose: () => void) {
  const mutation = useUpdateProjectMutation();
  const [error, setError] = useState<unknown>(null);

  const submit = async ({
    name,
    description,
    defaultRootTemplateId,
    defaultDeriveTemplateId,
  }: ProjectFormValues): Promise<ProjectField | undefined> => {
    setError(null);
    try {
      await mutation.mutateAsync({
        projectId: project.id,
        name,
        description,
        defaultRootTemplateId: templateIdOrNull(defaultRootTemplateId),
        defaultDeriveTemplateId: templateIdOrNull(defaultDeriveTemplateId),
        expectedRevision: project.revision,
      });
      showToast({ message: "保存しました" });
      onClose();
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
