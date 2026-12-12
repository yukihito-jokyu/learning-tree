import { useQuery } from "@tanstack/react-query";
import { useNavigate, useParams } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Header } from "@learning-tree/ui/components/header";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { YouTubePlayer } from "@learning-tree/ui/player/youtube-player";
import { videoListQueryOptions } from "../../queries/video";
import { LoadError } from "../app-shell/load-error";
import { DeriveLink, FixLink } from "./derive-link";
import { unavailableText, videoMeta } from "../project/video-text";

// スマホアプリの動画の画面（ui.md の「スマホアプリ プロジェクトと動画」の動画の画面の再生の枠）。プロジェクトの動画の一覧から読む。
// YouTube に上がっていない動画は「PCで公開すると見られます」と、公開中に手直しして前の版だけが上がっている動画は
// 「PCで反映すると見られます」と示す（同じ節の表示状態。反映の文は作業役の案（人の確認待ち、#306））。
// 切り出せる（完了の）動画には「派生を頼む」を置き、頼む画面の派生へ移る（ui.md の同じ節の操作と可否）。完了の動画には「手直しする」も
// 置き、手直しの画面へ移る（#80 で足す入口は人が決めた（2026-12-09、PR #260 の質問で答えた））
export function VideoScreen() {
  const { projectId, videoId } = useParams({ from: "/projects/$projectId/videos/$videoId/" });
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
          <Banner kind="warning" {...unavailableText(video)} />
        ) : (
          <YouTubePlayer videoId={video.youTubeVideoId} title={video.title} />
        )}
        {meta === "" ? null : <p className="text-label text-muted-foreground">{meta}</p>}
        <DeriveLink projectId={projectId} video={video} />
        <FixLink projectId={projectId} video={video} />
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
