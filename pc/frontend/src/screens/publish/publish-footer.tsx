import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import type { PublicationResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { PublishConfirmDialog } from "./publish-confirm-dialog";
import { UnpublishDialog } from "./unpublish-dialog";
import type { usePublishPanel } from "./use-publish-panel";
import { useUnpublish } from "./use-unpublish";

type PublishFooterProps = {
  publication: PublicationResponse;
  // 選んだプロジェクトの欄の判断（「公開する」と、その確かめに使う）
  panel: ReturnType<typeof usePublishPanel>;
};

// 選んだプロジェクトの欄の下の区画（デザインの Publish.dc.html）。まだ公開ページが無ければ「公開する」を、公開していないとき以外は
// 「公開をやめる」を置き、それぞれの確かめのモーダルを持つ。「公開をやめる」はデザインでは公開中だけに出すが、準備中・反映中で
// 進めなくなった公開から抜け、公開をやめている間に止まった依頼を作り直すのにも使う（作業役の案（人の確認待ち、#87））。
// 公開をやめるのを断られた理由は、この区画の上に出す
export function PublishFooter({ publication, panel }: PublishFooterProps) {
  const unpublish = useUnpublish({ publication });

  return (
    <>
      {panel.first || unpublish.canUnpublish ? (
        <div className="mt-auto flex flex-col gap-2.5 border-t border-border pt-4">
          {unpublish.banner === null ? null : (
            <Banner kind="destructive" title={unpublish.banner.title} description={unpublish.banner.description} />
          )}
          {panel.first ? (
            <Button
              className="w-full"
              disabled={panel.startDisabled}
              pending={panel.pending && !panel.confirming}
              onClick={() => void panel.start()}
            >
              公開する
            </Button>
          ) : null}
          {unpublish.canUnpublish ? (
            <Button
              variant="outline"
              className="w-full text-destructive"
              pending={unpublish.pending && !unpublish.asking}
              onClick={unpublish.ask}
            >
              公開をやめる
            </Button>
          ) : null}
        </div>
      ) : null}
      <PublishConfirmDialog
        open={panel.confirming}
        projectName={publication.projectName}
        scopeText={panel.scopeText}
        viewer={panel.viewer}
        pageUrl={publication.pageUrl}
        pending={panel.pending}
        onConfirm={() => void panel.confirm()}
        onCancel={panel.cancelConfirm}
      />
      <UnpublishDialog
        open={unpublish.asking}
        projectName={publication.projectName}
        pending={unpublish.pending}
        onConfirm={() => void unpublish.confirm()}
        onCancel={unpublish.cancel}
      />
    </>
  );
}
