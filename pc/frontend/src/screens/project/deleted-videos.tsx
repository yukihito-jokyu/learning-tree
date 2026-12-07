import { useQuery } from "@tanstack/react-query";
import { useId } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { deletedVideoListQueryOptions } from "../../queries/video";
import { DeletedVideoRow } from "./deleted-video-row";
import type { VideoRestore } from "./use-video-restore";

type DeletedVideosProps = {
  projectId: string;
  restore: VideoRestore;
};

// ツリーの「削除した動画」（ui.md の「ツリー」の「30日の間に元に戻せる動画の一覧と「元に戻す」」）。帯のマップの下に置き、
// 削除のまとまりごとに削除した動画の題と「元に戻す」を出す。判断は use-video-restore.ts
export function DeletedVideos({ projectId, restore }: DeletedVideosProps) {
  const headingId = useId();
  const { data, error, isPending, refetch } = useQuery(deletedVideoListQueryOptions(projectId));
  const { restoreFromList, restoringId, bannerText, focusError, headingRef } = restore;

  const body = () => {
    if (isPending) {
      return <Skeleton className="h-14 w-full" />;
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
      return <p className="text-muted-foreground">30日の間に削除した動画はありません。</p>;
    }
    return (
      <ul className="flex flex-col rounded-lg border border-border">
        {data.map((item) => (
          <DeletedVideoRow
            key={item.deleteGroupId}
            item={item}
            pending={restoringId === item.deleteGroupId}
            disabled={restoringId !== undefined}
            onRestore={restoreFromList}
          />
        ))}
      </ul>
    );
  };

  return (
    <section aria-labelledby={headingId} className="flex flex-col gap-3">
      <h2 id={headingId} ref={headingRef} tabIndex={-1} className="text-subheading outline-none">
        削除した動画
      </h2>
      {bannerText === null ? null : (
        <div ref={focusError} tabIndex={-1} className="outline-none">
          <Banner kind="destructive" {...bannerText} />
        </div>
      )}
      {body()}
    </section>
  );
}
