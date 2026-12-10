import { useQuery } from "@tanstack/react-query";
import { useNavigate, useParams } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Header } from "@learning-tree/ui/components/header";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { videoListQueryOptions } from "../../queries/video";
import { LoadError } from "../app-shell/load-error";
import { VideoFixBody } from "./video-fix-body";

// スマホアプリの手直しの画面（ui.md の「スマホアプリ 手直し」）。デザインに手直しの画面が無いので、下の階層の画面と同じく Header の
// 「戻る」で動画の画面へ戻る。動画の題はプロジェクトの動画の一覧から読み、完了でない動画は直せないことを示す
export function VideoFixScreen() {
  const { projectId, videoId } = useParams({ from: "/projects/$projectId/videos/$videoId/fix" });
  const navigate = useNavigate();
  const videos = useQuery(videoListQueryOptions(projectId));
  const video = videos.data?.items?.find((item) => item.id === videoId);
  const back = () => void navigate({ to: "/projects/$projectId/videos/$videoId", params: { projectId, videoId } });

  const body = () => {
    if (videos.isPending) {
      return <Skeleton className="h-16 w-full" />;
    }
    if (videos.isError) {
      return <LoadError error={videos.error} onRetry={() => void videos.refetch()} />;
    }
    if (video === undefined) {
      // 開いている間に PC で消された。文は PC の VIDEO_NOT_FOUND と同じ
      return (
        <Banner kind="warning" title="動画が見つかりませんでした。" description="動画の一覧から選び直してください。" />
      );
    }
    if (video.state !== "ready" || video.failed) {
      return (
        <Banner kind="warning" title="完了した動画だけを直せます。" description="作成が終わってから開いてください。" />
      );
    }
    return (
      <VideoFixBody
        projectId={projectId}
        video={video}
        openQueue={() => void navigate({ to: "/queue" })}
        onRequested={back}
      />
    );
  };

  return (
    <>
      <Header
        title={video === undefined ? "手直し" : `「${video.title}」の手直し`}
        backLabel="動画に戻る"
        onBack={back}
      />
      <main className="flex flex-col gap-4 px-5 pt-5 pb-6">{body()}</main>
    </>
  );
}
