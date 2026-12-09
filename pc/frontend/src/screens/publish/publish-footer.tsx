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

// 選んだプロジェクトの欄の下の区画（デザインの Publish.dc.html）。まだ公開ページが無ければ「公開する」を、公開中・準備中・反映中と、
// 公開をやめている run に取り消しか失敗の依頼があって止まっているときは「公開をやめる」を置き、それぞれの確かめのモーダルを持つ。並びと見た目はデザインに合わせ、全幅のボタンを縦に置き、「公開する」は
// 主、「公開をやめる」は控えめで赤い文字にする。デザインは公開中だけに「公開をやめる」を出すが、準備中・反映中で進めなくなった公開から
// 抜けるのにも使う。準備中は、取り消した依頼を作り直す「公開する」（公開の設計の10）の下に並べる（人が決めた（2026-12-09、
// PR #257 の質問で答えた））。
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
