import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { videoListQueryOptions } from "../../queries/video";
import { useVideoPlayer } from "./use-video-player";
import { VideoList } from "./video-list";
import { VideoPlayer } from "./video-player";

// プロジェクトの画面の再生の枠と動画の一覧。一覧は map_changed で読み直す（作り終えた動画が押せるようになる）
export function ProjectVideos({ projectId }: { projectId: string }) {
  const { data, error, isPending, refetch } = useQuery(videoListQueryOptions(projectId));
  const player = useVideoPlayer();

  if (isPending) {
    return <Skeleton className="aspect-video w-full" />;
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
  return (
    <>
      <VideoPlayer player={player} video={data.find((video) => video.id === player.videoId)} />
      <VideoList
        videos={data}
        playingId={player.videoId}
        onPlay={(videoId) => {
          player.play(videoId);
        }}
      />
    </>
  );
}
