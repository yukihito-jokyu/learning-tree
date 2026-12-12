import { Badge } from "@learning-tree/ui/components/badge";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { Switch } from "@learning-tree/ui/components/switch";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { useNotifySection } from "./use-notify-section";

const headingId = "settings-notice";

// 設定の「お知らせ」の区画（デザインの PhoneRequest2.dc.html の「お知らせ」、ui.md の「知らせの設定」と「知らせの状態」）。
// 見出しはデザインのとおり読み上げだけにし、スイッチ「できたら知らせる」の下に状態のバッジと理由の1行を置く
export function NotifySection() {
  const { query, enabled, pending, badge, reasonText, canOpenSettings, failure, toggle, openSettings } =
    useNotifySection();

  const body = () => {
    if (query.isPending) {
      return <Skeleton className="my-3 h-24 w-full" />;
    }
    if (query.isError) {
      const text = errorMessage(query.error);
      return (
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => void query.refetch()}
        />
      );
    }
    return (
      <>
        <Switch
          label="できたら知らせる"
          description="作成が終わったときと、失敗したとき"
          checked={enabled}
          disabled={pending}
          onCheckedChange={toggle}
        />
        {badge === undefined ? null : (
          <div className="flex flex-col items-start gap-2 border-t border-border pt-3 pb-3">
            <div className="flex items-center gap-2">
              <span className="text-caption text-muted-foreground">知らせの状態</span>
              <Badge kind={badge.kind}>{badge.label}</Badge>
            </div>
            {reasonText === undefined ? null : <p className="text-body">{reasonText}</p>}
            {canOpenSettings ? (
              <Button type="button" variant="outline" className="w-full" onClick={openSettings}>
                Androidの設定を開く
              </Button>
            ) : null}
          </div>
        )}
      </>
    );
  };

  return (
    <section aria-labelledby={headingId} className="flex flex-col rounded-lg border border-border bg-card px-4 py-1">
      <h2 id={headingId} className="sr-only">
        お知らせ
      </h2>
      {failure === undefined ? null : (
        <Banner kind="destructive" title={failure.title} description={failure.description} className="mt-3" />
      )}
      {body()}
    </section>
  );
}
