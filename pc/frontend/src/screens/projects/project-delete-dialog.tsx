import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useProjectDelete } from "./use-project-delete";

type ProjectDeleteDialogProps = {
  project: ProjectResponse;
  // 「やめる」と Esc で呼ぶ
  onClose: () => void;
  // 削除できたときに呼ぶ。閉じて、フォーカスの行き先を決めるのは使う側
  onDeleted: () => void;
};

// 削除の確かめ（デザインの ProjectList.dc.html の削除の確認）。一緒に消える本数と、フォルダの中のファイルが消えることと
// 元に戻せないことを示す（ui.md）。判断は use-project-delete.ts
export function ProjectDeleteDialog({ project, onClose, onDeleted }: ProjectDeleteDialogProps) {
  const { counting, counts, bannerText, blocked, focusFirstButton, confirm, pending, confirmDisabled } =
    useProjectDelete(project, onDeleted);

  const banner = () => {
    if (bannerText === null) {
      return null;
    }
    if (blocked) {
      return (
        <div ref={focusFirstButton}>
          <Banner kind="destructive" {...bannerText} />
        </div>
      );
    }
    return <Banner kind="destructive" {...bannerText} />;
  };

  const body = () => {
    if (counting) {
      return <p className="text-muted-foreground">一緒に消える動画の本数を数えています。</p>;
    }
    if (counts === undefined) {
      return null;
    }
    return (
      <p>
        元の動画{counts.rootCount}本と派生{counts.derivedCount}
        本、フォルダの中のファイルがすべて消えます。元に戻せません。
      </p>
    );
  };

  return (
    <Dialog
      open
      title={`「${project.name}」を削除しますか`}
      confirmLabel="削除する"
      confirmVariant="destructive"
      pending={pending}
      confirmDisabled={confirmDisabled}
      onConfirm={confirm}
      onCancel={onClose}
    >
      <div className="flex flex-col gap-3">
        {banner()}
        {body()}
      </div>
    </Dialog>
  );
}
