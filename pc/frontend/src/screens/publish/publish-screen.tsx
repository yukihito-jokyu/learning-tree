import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { publicationListQueryOptions } from "../../queries/publication";
import { PublishContent } from "./publish-content";

// Web公開の管理の画面（publish/ui.md の「Web公開の管理」、デザインの Publish.dc.html）。左にプロジェクトごとの公開の状態の表、
// 右に選んだプロジェクトの欄を並べる。知らせ publication_changed で表を読み直す（notifications.ts）
export function PublishScreen() {
  const { data, error, isPending, refetch } = useQuery(publicationListQueryOptions());
  const [selectedId, setSelectedId] = useState<string | null>(null);

  const body = () => {
    if (isPending) {
      return (
        <div className="flex flex-wrap items-start gap-6">
          <Skeleton className="h-60 grow-999 basis-130 rounded-lg" />
          <Skeleton className="h-100 grow basis-90 rounded-lg" />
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
    return <PublishContent publications={data} selectedId={selectedId} onSelect={setSelectedId} />;
  };

  return (
    <div className="flex max-w-300 flex-col gap-5 p-8">
      <header className="flex flex-col gap-0.5">
        <h1 className="text-title">Web公開</h1>
        <p className="text-label text-muted-foreground">
          プロジェクトごとに、見るだけのページを公開します。作成中の動画は載りません。
        </p>
      </header>
      {body()}
    </div>
  );
}
