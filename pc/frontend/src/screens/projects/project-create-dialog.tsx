import { useNavigate } from "@tanstack/react-router";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { showToast } from "@learning-tree/ui/components/toast";
import { useCreateProjectMutation } from "../../queries/project";
import { templateIdOrNull } from "./project-fields";
import { ProjectForm } from "./project-form";

type ProjectCreateDialogProps = {
  // 「やめる」・「閉じる」・Esc で呼ぶ
  onClose: () => void;
};

// プロジェクトを作るモーダル（デザインの ProjectList.dc.html の「新しいプロジェクト」）。作るとそのプロジェクトの画面（マップ）を開く（ui.md）
export function ProjectCreateDialog({ onClose }: ProjectCreateDialogProps) {
  const mutation = useCreateProjectMutation();
  const navigate = useNavigate();

  return (
    <FormDialog
      open
      title="新しいプロジェクト"
      description="動画のまとまりごとに作ります。作ったら、そのままマップを開きます。"
      closeButton
      closeDisabled={mutation.isPending}
      onClose={onClose}
      className="max-w-140"
    >
      <ProjectForm
        initial={{ name: "", description: "", defaultRootTemplateId: "", defaultDeriveTemplateId: "" }}
        error={mutation.error}
        pending={mutation.isPending}
        submitLabel="作ってマップを開く"
        onSubmit={({ name, description, defaultRootTemplateId, defaultDeriveTemplateId }) => {
          mutation.mutate(
            {
              name,
              description,
              defaultRootTemplateId: templateIdOrNull(defaultRootTemplateId),
              defaultDeriveTemplateId: templateIdOrNull(defaultDeriveTemplateId),
            },
            {
              onSuccess: (res) => {
                if (res === null) {
                  return;
                }
                showToast({ message: `「${name.trim()}」を作りました` });
                void navigate({ to: "/projects/$projectId", params: { projectId: res.projectId } });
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
