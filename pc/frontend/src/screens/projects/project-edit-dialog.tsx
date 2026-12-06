import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { showToast } from "@learning-tree/ui/components/toast";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useUpdateProjectMutation } from "../../queries/project";
import { ProjectForm } from "./project-form";

type ProjectEditDialogProps = {
  // 欄の初めの値と、直すときに送る版。一覧を読み直したら新しい内容で渡し直す
  project: ProjectResponse;
  // 「やめる」・Esc・保存できたときに呼ぶ
  onClose: () => void;
};

// プロジェクトの名前と説明を直すモーダル（デザインの ProjectList.dc.html の「名前と説明を変える」）。
// 保存の答えで一覧を読み直す。REVISION_CONFLICT のときは読み直した新しい内容で欄を作り直し、誤りの Banner は出し続ける
// （変更をこのモーダルで持ち、作り直すのは欄だけにする）
export function ProjectEditDialog({ project, onClose }: ProjectEditDialogProps) {
  const mutation = useUpdateProjectMutation();

  return (
    <FormDialog
      open
      title="名前と説明を直す"
      closeDisabled={mutation.isPending}
      onClose={onClose}
      className="max-w-120"
    >
      <ProjectForm
        key={project.revision}
        name={project.name}
        description={project.description}
        error={mutation.error}
        pending={mutation.isPending}
        submitLabel="保存する"
        onSubmit={(name, description) => {
          mutation.mutate(
            { projectId: project.id, name, description, expectedRevision: project.revision },
            {
              onSuccess: () => {
                showToast({ message: `「${name.trim()}」を保存しました` });
                onClose();
              },
            },
          );
        }}
        onInvalid={mutation.reset}
        onCancel={onClose}
      />
    </FormDialog>
  );
}
