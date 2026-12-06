import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectForm } from "./project-form";
import { useProjectEdit } from "./use-project-edit";

type ProjectEditDialogProps = {
  // 欄の初めの値と、直すときに送る版。一覧を読み直したら新しい内容で渡し直す
  project: ProjectResponse;
  // 「やめる」・Esc・保存できたときに呼ぶ
  onClose: () => void;
};

// プロジェクトの名前・説明・既定のテンプレートを直すモーダル（デザインの ProjectList.dc.html の「名前と説明を変える」に、
// 作るモーダルと同じ既定のテンプレートの欄を足したもの。欄を2列に並べるので、幅は作るモーダルと同じにする）。
// 一覧を読み直して版が変わったら、新しい内容で欄を作り直す（変更と誤りはこのモーダルで持ち、作り直すのは欄だけにする）。
// 判断は use-project-edit.ts
export function ProjectEditDialog({ project, onClose }: ProjectEditDialogProps) {
  const { error, pending, submit, clearError } = useProjectEdit(project, onClose);

  return (
    <FormDialog open title="プロジェクトを直す" closeDisabled={pending} onClose={onClose} className="max-w-140">
      <ProjectForm
        key={project.revision}
        initial={{
          name: project.name,
          description: project.description,
          defaultRootTemplateId: project.defaultRootTemplateId ?? "",
          defaultDeriveTemplateId: project.defaultDeriveTemplateId ?? "",
          // 声は作るときだけ選ぶ（直すモーダルには欄を出さず、送らない）
          voice: "",
        }}
        error={error}
        pending={pending}
        submitLabel="保存する"
        onSubmit={submit}
        onInvalid={clearError}
        onCancel={onClose}
      />
    </FormDialog>
  );
}
