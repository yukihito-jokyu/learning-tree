import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { emptyFormValues } from "./project-fields";
import { ProjectForm } from "./project-form";
import { useProjectCreate } from "./use-project-create";

type ProjectCreateDialogProps = {
  // 「やめる」・「閉じる」・Esc で呼ぶ
  onClose: () => void;
};

// プロジェクトを作るモーダル（デザインの ProjectList.dc.html の「新しいプロジェクト」）。判断は use-project-create.ts
export function ProjectCreateDialog({ onClose }: ProjectCreateDialogProps) {
  const { error, pending, submit, clearError } = useProjectCreate();

  return (
    <FormDialog
      open
      title="新しいプロジェクト"
      description="動画のまとまりごとに作ります。作ったら、そのままマップを開きます。"
      closeButton
      closeDisabled={pending}
      onClose={onClose}
      className="max-w-140"
    >
      <ProjectForm
        initial={emptyFormValues}
        withVoice
        error={error}
        pending={pending}
        submitLabel="作ってマップを開く"
        onSubmit={submit}
        onInvalid={clearError}
        onCancel={onClose}
      />
    </FormDialog>
  );
}
