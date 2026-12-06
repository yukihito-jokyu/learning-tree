import { useQuery } from "@tanstack/react-query";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { ClockIcon } from "@learning-tree/ui/icons/clock";
import { errorMessage } from "../../error-messages";
import { requestListQueryOptions } from "../../queries/request";
import { QueueContent } from "./queue-content";

// 作成キューの画面（ui.md の「作成キュー」、デザインの Queue.dc.html）。見出しの下に絞り込みと件数、
// その下に依頼の一覧と、選んだ依頼の中身を並べる。queue_changed を受けると読み直す（notifications.ts）
export function QueueScreen() {
  const { data, error, isPending, refetch } = useQuery(requestListQueryOptions());

  const body = () => {
    if (isPending) {
      return (
        <div className="flex flex-col gap-5">
          <Skeleton className="h-14 w-110" />
          <Skeleton className="h-60 rounded-lg" />
        </div>
      );
    }
    if (error !== null) {
      const text = errorMessage(error);
      return (
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => {
            void refetch();
          }}
        />
      );
    }
    if (data.length === 0) {
      return (
        <EmptyState
          icon={<ClockIcon className="size-8" />}
          title="ここに出る依頼はありません"
          description="プロジェクトのマップの「動画を作る」で頼むと、ここに入ります。"
        />
      );
    }
    return <QueueContent requests={data} />;
  };

  return (
    <div className="flex max-w-300 flex-col gap-5 p-8">
      <header className="flex flex-col gap-0.5">
        <h1 className="text-title">作成キュー</h1>
        <p className="text-label text-muted-foreground">1本ずつ、上から順に作ります。</p>
      </header>
      {body()}
    </div>
  );
}
