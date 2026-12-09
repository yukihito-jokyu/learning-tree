import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { PublishBanners } from "./publish-banners";
import { PublishConfirmDialog } from "./publish-confirm-dialog";
import { PublishLink } from "./publish-link";
import { PublishPassphrase } from "./publish-passphrase";
import { PublishScopeField } from "./publish-scope-field";
import { PublishViewerField } from "./publish-viewer-field";
import type { PublishPanelOptions } from "./use-publish-panel";
import { usePublishPanel } from "./use-publish-panel";

// 選んだプロジェクトの欄（デザインの Publish.dc.html の右の欄）。状態・公開リンク・作った合言葉・載せる範囲・見られる人と、
// 公開する・反映するのボタンを出す。「反映する」は公開ページがあるときに Banner の下へ、「公開する」はまだ無いときに下の区画へ
// 置く（デザインのとおり）。下の区画の「公開をやめる」は #87 で足す。判断は use-publish-panel.ts にある
export function PublishPanel({ publication }: PublishPanelOptions) {
  const panel = usePublishPanel({ publication });
  const { passphrase, status } = panel;

  return (
    <aside
      aria-label="選んだプロジェクト"
      className="flex min-w-0 grow basis-90 flex-col gap-4 rounded-lg border border-border bg-card p-5"
    >
      <Badge kind={status.badge} className="self-start">
        {status.label}
      </Badge>
      <h2 className="text-heading">{publication.projectName}</h2>
      <PublishBanners error={panel.banner} pendingCount={panel.pendingCount} />
      {panel.first ? null : (
        <Button
          className="w-full"
          disabled={panel.startDisabled}
          pending={panel.pending}
          onClick={() => void panel.start()}
        >
          反映する
        </Button>
      )}
      {publication.pageUrl === "" ? null : (
        <PublishLink
          pageUrl={publication.pageUrl}
          onCopy={() => void panel.copyLink()}
          onOpen={() => void panel.openPage()}
        />
      )}
      {passphrase === null ? null : (
        <PublishPassphrase
          passphrase={passphrase}
          onCopy={() => void panel.copyPassphrase()}
          onDismiss={panel.dismissPassphrase}
        />
      )}
      <PublishScopeField
        projectId={publication.projectId}
        scope={panel.scope}
        onScopeChange={panel.changeScope}
        rootVideos={panel.rootVideos}
        roots={panel.roots}
        onToggleRoot={panel.toggleRoot}
        rootsError={panel.rootsError}
        readyCount={panel.readyCount}
      />
      <PublishViewerField
        projectId={publication.projectId}
        viewer={panel.viewer}
        onViewerChange={panel.changeViewer}
        canRenew={panel.canRenewPassphrase}
        pending={panel.pending}
        onRenew={() => void panel.renewPassphrase()}
      />
      {panel.first ? (
        <div className="mt-auto flex flex-col gap-2.5 border-t border-border pt-4">
          <Button
            className="w-full"
            disabled={panel.startDisabled}
            pending={panel.pending && !panel.confirming}
            onClick={() => void panel.start()}
          >
            公開する
          </Button>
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
    </aside>
  );
}
