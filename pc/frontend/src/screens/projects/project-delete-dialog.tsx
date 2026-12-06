import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import { showToast } from "@learning-tree/ui/components/toast";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorMessage } from "../../error-messages";
import { projectDeletePreviewQueryOptions, useDeleteProjectMutation } from "../../queries/project";

type ProjectDeleteDialogProps = {
  project: ProjectResponse;
  // 「やめる」と Esc で呼ぶ
  onClose: () => void;
  // 削除できたときに呼ぶ。閉じて、フォーカスの行き先を決めるのは使う側
  onDeleted: () => void;
};

// 削除の確かめ。先に一緒に消える本数を数え、フォルダの中のファイルが消えることと元に戻せないことを示す（ui.md）。
// 「削除する」で同じ ID のプロジェクトを削除し、消せたら閉じて知らせる。失敗は閉じずに Banner で出す
export function ProjectDeleteDialog({ project, onClose, onDeleted }: ProjectDeleteDialogProps) {
  const preview = useQuery(projectDeletePreviewQueryOptions(project.id));
  const mutation = useDeleteProjectMutation();

  const failure = mutation.error ?? preview.error;

  const body = () => {
    if (preview.isPending) {
      return <p className="text-muted-foreground">一緒に消える動画の本数を数えています。</p>;
    }
    if (preview.error !== null) {
      return null;
    }
    const { rootCount, derivedCount } = preview.data;
    return (
      <p>
        元の動画{rootCount}本と派生{derivedCount}
        本も一緒に消えます。プロジェクトのフォルダの中のファイルもすべて消えます。
        <span className="font-bold">元に戻せません。</span>
      </p>
    );
  };

  return (
    <Dialog
      open
      title={`「${project.name}」を削除しますか？`}
      confirmLabel="削除する"
      confirmVariant="destructive"
      pending={mutation.isPending}
      confirmDisabled={preview.data === undefined}
      onConfirm={() => {
        mutation.mutate(
          { projectId: project.id },
          {
            onSuccess: () => {
              showToast({ message: `「${project.name}」を削除しました` });
              onDeleted();
            },
          },
        );
      }}
      onCancel={onClose}
    >
      <div className="flex flex-col gap-3">
        {failure === null ? null : <Banner kind="destructive" {...errorMessage(failure)} />}
        {body()}
      </div>
    </Dialog>
  );
}
