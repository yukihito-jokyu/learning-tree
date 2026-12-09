import { useQuery } from "@tanstack/react-query";
import { useNavigate, useParams } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Header } from "@learning-tree/ui/components/header";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { YouTubePlayer } from "@learning-tree/ui/player/youtube-player";
import { videoListQueryOptions } from "../../queries/video";
import { LoadError } from "../app-shell/load-error";
import { videoMeta } from "../project/video-text";

// スマホアプリの動画の画面（ui.md の「スマホアプリ プロジェクトと動画」の動画の画面の再生の枠）。プロジェクトの動画の一覧から読む。
// YouTube に上がっていない動画は「PCで公開すると見られます」と示す（同じ節の表示状態）。
// 「派生を頼む」は #77、「手直し」はまだ持ち主の issue が無いので置かない（作業役の案（人の確認待ち、#78））
export function VideoScreen() {
  const { projectId, videoId } = useParams({ from: "/projects/$projectId/videos/$videoId" });
  const navigate = useNavigate();
  const videos = useQuery(videoListQueryOptions(projectId));
  const video = videos.data?.items?.find((item) => item.id === videoId);
  const back = () => void navigate({ to: "/projects/$projectId", params: { projectId } });

  const body = () => {
    if (videos.isPending) {
      return <Skeleton className="aspect-video w-full" />;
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
    const meta = videoMeta(video);
    return (
      <>
        {video.youTubeVideoId === null ? (
          <Banner
            kind="warning"
            title={video.state === "making" ? "作成中です" : "PCで公開すると見られます"}
            description={
              video.state === "making"
                ? "できあがってPCで公開すると、ここで見られます。"
                : "PCでこのプロジェクトを公開すると、ここで再生できます。"
            }
          />
        ) : (
          <YouTubePlayer videoId={video.youTubeVideoId} title={video.title} />
        )}
        {meta === "" ? null : <p className="text-label text-muted-foreground">{meta}</p>}
      </>
    );
  };

  return (
    <>
      <Header title={video?.title ?? "動画"} backLabel="動画の一覧に戻る" onBack={back} />
      <main className="flex flex-col gap-4 px-5 pt-5 pb-6">{body()}</main>
    </>
  );
}
