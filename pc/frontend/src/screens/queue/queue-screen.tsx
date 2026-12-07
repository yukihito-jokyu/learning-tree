import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { requestListQueryOptions } from "../../queries/request";
import { QueueContent } from "./queue-content";
import { QueueControlBanners, QueueControlButton } from "./queue-control";
import { screenTitleId } from "./use-queue-cancel";
import { useQueueControl } from "./use-queue-control";

// 作成キューの画面（ui.md の「作成キュー」、デザインの Queue.dc.html）。見出しの下に絞り込みと件数、
// その下に依頼の一覧と、選んだ依頼の中身を並べる（依頼が無いときの空の画面も QueueContent）。queue_changed を受けると読み直す（notifications.ts）。
// 見出しの右にキューを止める・再開するボタンを、止めている間は見出しの下に注意の帯を置く
export function QueueScreen() {
  const { data, error, isPending, refetch } = useQuery(requestListQueryOptions());
  const control = useQueueControl();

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
    return <QueueContent requests={data} />;
  };

  return (
    <div className="flex max-w-300 flex-col gap-5 p-8">
      <header className="flex flex-wrap items-center gap-4">
        <div className="mr-auto flex flex-col gap-0.5">
          {/* 依頼をすぐ取り消した後のフォーカスの行き先（右の枠が別の依頼か空の画面に替わるため）。Tab では止まらない */}
          <h1
            id={screenTitleId}
            tabIndex={-1}
            className="self-start rounded-sm text-title outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            作成キュー
          </h1>
          <p className="text-label text-muted-foreground">1本ずつ、上から順に作ります。</p>
        </div>
        <QueueControlButton control={control} />
      </header>
      <QueueControlBanners control={control} />
      {body()}
    </div>
  );
}
