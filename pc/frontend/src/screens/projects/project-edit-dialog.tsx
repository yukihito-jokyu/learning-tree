import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { showToast } from "@learning-tree/ui/components/toast";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useUpdateProjectMutation } from "../../queries/project";
import { templateIdOrNull } from "./project-fields";
import { ProjectForm } from "./project-form";

type ProjectEditDialogProps = {
  // 欄の初めの値と、直すときに送る版。一覧を読み直したら新しい内容で渡し直す
  project: ProjectResponse;
  // 「やめる」・Esc・保存できたときに呼ぶ
  onClose: () => void;
};

// プロジェクトの名前・説明・既定のテンプレートを直すモーダル（デザインの ProjectList.dc.html の「名前と説明を変える」に、
// 作るモーダルと同じ既定のテンプレートの欄を足したもの。欄を2列に並べるので、幅は作るモーダルと同じにする）。
// 保存の答えで一覧を読み直す。REVISION_CONFLICT のときは読み直した新しい内容で欄を作り直し、誤りの Banner は出し続ける
// （変更をこのモーダルで持ち、作り直すのは欄だけにする）
export function ProjectEditDialog({ project, onClose }: ProjectEditDialogProps) {
  const mutation = useUpdateProjectMutation();

  return (
    <FormDialog
      open
      title="プロジェクトを直す"
      closeDisabled={mutation.isPending}
      onClose={onClose}
      className="max-w-140"
    >
      <ProjectForm
        key={project.revision}
        initial={{
          name: project.name,
          description: project.description,
          defaultRootTemplateId: project.defaultRootTemplateId ?? "",
          defaultDeriveTemplateId: project.defaultDeriveTemplateId ?? "",
        }}
        error={mutation.error}
        pending={mutation.isPending}
        submitLabel="保存する"
        onSubmit={({ name, description, defaultRootTemplateId, defaultDeriveTemplateId }) => {
          mutation.mutate(
            {
              projectId: project.id,
              name,
              description,
              defaultRootTemplateId: templateIdOrNull(defaultRootTemplateId),
              defaultDeriveTemplateId: templateIdOrNull(defaultDeriveTemplateId),
              expectedRevision: project.revision,
            },
            {
              onSuccess: () => {
                showToast({ message: "保存しました" });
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
