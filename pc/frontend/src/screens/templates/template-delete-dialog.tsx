import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import type { TemplateDeleting } from "./use-template-delete";

// 削除の確かめ（デザインの Templates.dc.html の「削除の確認」。判断は useTemplateDelete）。作った動画は消えないことと、
// 元に戻せないことを示す。下書きはもともと作るときの選択肢に出ないので、選択肢から消えることは示さない
export function TemplateDeleteDialog({ deleting }: { deleting: TemplateDeleting }) {
  const { template, name, bodyRef, blockedBy, gone, banner, cancelOnly, pending, confirm, cancel } = deleting;

  const body = () => {
    if (gone) {
      return null;
    }
    if (blockedBy !== null) {
      return (
        <>
          <p>
            {blockedBy.text.title}
            {blockedBy.text.description}
          </p>
          {blockedBy.projectNames.length === 0 ? null : (
            <p>
              既定にしているプロジェクト：{blockedBy.projectNames.map((projectName) => `「${projectName}」`).join("")}
            </p>
          )}
        </>
      );
    }
    return template.state === "draft" ? (
      <p>これまでに作った動画は消えません。元に戻せません。</p>
    ) : (
      <p>これまでに作った動画は消えません。このテンプレートは、作るときの選択肢から消えます。元に戻せません。</p>
    );
  };

  const content = (
    <div ref={bodyRef} className="flex flex-col gap-3">
      {banner === null ? null : <Banner kind="destructive" {...banner} />}
      {body()}
    </div>
  );
  const title = `「${name}」を削除しますか`;

  // 同じ位置の同じ部品なので、実行のボタンを外しても dialog は開いたまま作り直されない
  return cancelOnly ? (
    <Dialog open title={title} pending={pending} onCancel={cancel}>
      {content}
    </Dialog>
  ) : (
    <Dialog
      open
      title={title}
      pending={pending}
      onCancel={cancel}
      confirmLabel="削除する"
      confirmVariant="destructive"
      onConfirm={confirm}
    >
      {content}
    </Dialog>
  );
}
