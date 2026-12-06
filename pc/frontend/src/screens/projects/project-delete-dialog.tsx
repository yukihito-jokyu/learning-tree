import { useQuery } from "@tanstack/react-query";
import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import { showToast } from "@learning-tree/ui/components/toast";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";
import { projectDeletePreviewQueryOptions, useDeleteProjectMutation } from "../../queries/project";

type ProjectDeleteDialogProps = {
  project: ProjectResponse;
  // 「やめる」と Esc で呼ぶ
  onClose: () => void;
  // 削除できたときに呼ぶ。閉じて、フォーカスの行き先を決めるのは使う側
  onDeleted: () => void;
};

// 待ち・作成中・取り消し中の依頼があって削除を断られたとき（STATE_CONFLICT）の文（ui.md の「プロジェクト一覧・プロジェクトを作る」）。
// 読み直しても依頼は残るので、共通の文ではなく、理由と次の一手を示す
const activeRequestMessage = {
  title: "作成キューに待ちか作成中の依頼があるので削除できません。",
  description: "依頼が終わるか取り消してから、もう一度お試しください。",
};

// 断られたときだけ出る要素の ref に渡し、確かめの中の最初のボタン（やめる）へフォーカスを移す。
// 押した「削除する」が押せなくなるとフォーカスが外れるため。React は DOM を書き換えた後（「やめる」の disabled が外れた後）に ref をつなぐ。
// 部品の外に置いて同じ関数のままにし、描き直すたびにフォーカスを奪わないようにする
const focusFirstButton = (node: HTMLDivElement | null) => {
  node?.closest("dialog")?.querySelector("button")?.focus();
};

// 削除の確かめ（デザインの ProjectList.dc.html の削除の確認）。先に一緒に消える本数を数え、フォルダの中のファイルが消えることと元に戻せないことを示す（ui.md）。
// 「削除する」で同じ ID のプロジェクトを削除し、消せたら閉じて知らせる。失敗は閉じずに Banner で出す。
// 依頼があって断られたら、もう一度押しても同じなので「削除する」を押せなくし、フォーカスを「やめる」へ移す
export function ProjectDeleteDialog({ project, onClose, onDeleted }: ProjectDeleteDialogProps) {
  const preview = useQuery(projectDeletePreviewQueryOptions(project.id));
  const mutation = useDeleteProjectMutation();

  const failure = mutation.error ?? preview.error;
  const blocked = errorCode(mutation.error) === "STATE_CONFLICT";

  const banner = () => {
    if (failure === null) {
      return null;
    }
    if (blocked) {
      return (
        <div ref={focusFirstButton}>
          <Banner kind="destructive" {...activeRequestMessage} />
        </div>
      );
    }
    return <Banner kind="destructive" {...errorMessage(failure)} />;
  };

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
        元の動画{rootCount}本と派生{derivedCount}本、フォルダの中のファイルがすべて消えます。元に戻せません。
      </p>
    );
  };

  return (
    <Dialog
      open
      title={`「${project.name}」を削除しますか`}
      confirmLabel="削除する"
      confirmVariant="destructive"
      pending={mutation.isPending}
      confirmDisabled={preview.data === undefined || blocked}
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
        {banner()}
        {body()}
      </div>
    </Dialog>
  );
}
