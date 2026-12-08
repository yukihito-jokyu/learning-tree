import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { useVideoImages, videoListQueryOptions } from "../../queries/video";
import { ProjectMap } from "./project-map";
import { ProjectPlayer } from "./project-player";
import type { ProjectPlayerProps } from "./project-player";
import { useVideoPlayer } from "./use-video-player";
import { useWatchedRange } from "./use-watched-range";

// プロジェクトの画面の再生の枠と帯のマップ。動画の一覧は map_changed で読み直す（作り終えた動画が押せるようになり、
// 開いている動画の中身が変わったら再生の枠を読み直す）。再生の枠から届いた位置で再生した範囲を記録し、帯の再生した部分に見せる
export function ProjectVideos({ project }: Pick<ProjectPlayerProps, "project">) {
  const { data, error, isPending, refetch } = useQuery(videoListQueryOptions(project.id));
  const watched = useWatchedRange(project.id);
  const player = useVideoPlayer({ videos: data, onPosition: watched.observe, onLeave: watched.leave });
  // 帯に重ねる画面の画像。一覧を読む前は何も読まない
  const imageOf = useVideoImages(data ?? []);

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
      <ProjectPlayer project={project} player={player} video={data.find((video) => video.id === player.videoId)} />
      <ProjectMap
        projectId={project.id}
        videos={data}
        playingId={player.videoId}
        positionMs={player.positionMs}
        watchedOf={watched.watchedOf}
        imageOf={imageOf}
        onPlay={(video, startMs) => {
          player.play(video, startMs);
        }}
      />
    </>
  );
}
