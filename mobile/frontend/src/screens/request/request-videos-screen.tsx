import { useQuery } from "@tanstack/react-query";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { Header } from "@learning-tree/ui/components/header";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { FileTextIcon } from "@learning-tree/ui/icons/file-text";
import { videoListQueryOptions } from "../../queries/video";
import { LoadError } from "../app-shell/load-error";
import { VideoPickRows } from "./video-pick-rows";

const skeletonRows = 4;

// 派生を頼む動画を選ぶ画面（デザインの PhoneRequest2.dc.html の「派生を頼みたい動画を選んでください。」）。プロジェクトの動画を
// 親の下に派生が続く順で並べる。頼む画面の下の階層なので、Header で頼む画面へ戻る
export function RequestVideosScreen() {
  const { projectId } = useSearch({ from: "/request/videos" });
  const navigate = useNavigate();
  const videos = useQuery(videoListQueryOptions(projectId));
  const back = () => void navigate({ to: "/request", search: { kind: "derive", projectId } });

  const body = () => {
    if (videos.isPending) {
      return (
        <div className="flex flex-col gap-2">
          {Array.from({ length: skeletonRows }, (_, i) => (
            <Skeleton key={i} className="h-14 w-full" />
          ))}
        </div>
      );
    }
    if (videos.isError) {
      return <LoadError error={videos.error} onRetry={() => void videos.refetch()} />;
    }
    const items = videos.data?.items ?? [];
    if (items.length === 0) {
      return (
        <EmptyState
          icon={<FileTextIcon className="size-10" />}
          title="動画はまだありません"
          description="元の動画を頼んで、できあがると派生を頼めます。"
        />
      );
    }
    return <VideoPickRows projectId={projectId} videos={items} />;
  };

  return (
    <>
      <Header title="動画を選ぶ" backLabel="頼む画面に戻る" onBack={back} />
      <main className="flex flex-col gap-4 px-5 pt-5 pb-6">
        <p className="text-label text-muted-foreground">派生を頼みたい動画を選んでください。</p>
        {body()}
      </main>
    </>
  );
}
