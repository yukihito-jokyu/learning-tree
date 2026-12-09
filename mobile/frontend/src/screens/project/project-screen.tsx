import { useQuery } from "@tanstack/react-query";
import { useNavigate, useParams } from "@tanstack/react-router";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { Header } from "@learning-tree/ui/components/header";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import { projectListQueryOptions } from "../../queries/project";
import { videoListQueryOptions } from "../../queries/video";
import { LoadError } from "../app-shell/load-error";
import { VideoRows } from "./video-rows";

const skeletonRows = 6;

// スマホアプリのプロジェクトの動画の一覧（ui.md の「スマホアプリ プロジェクトと動画」の動画の一覧。深さと「どこから来たか」）。
// 動画を選ぶと動画の画面へ移る
export function ProjectScreen() {
  const { projectId } = useParams({ from: "/projects/$projectId/" });
  const navigate = useNavigate();
  const projects = useQuery(projectListQueryOptions());
  const videos = useQuery(videoListQueryOptions(projectId));
  const name = projects.data?.items?.find((project) => project.id === projectId)?.name ?? "プロジェクト";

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
          icon={<PlayIcon className="size-10" />}
          title="動画はまだありません"
          description="PCで元の動画を作ると、ここに出ます。"
        />
      );
    }
    return <VideoRows projectId={projectId} videos={items} />;
  };

  return (
    <>
      <Header title={name} backLabel="「プロジェクト」に戻る" onBack={() => void navigate({ to: "/projects" })} />
      <main className="flex flex-col gap-4 px-5 pt-5 pb-6">{body()}</main>
    </>
  );
}
