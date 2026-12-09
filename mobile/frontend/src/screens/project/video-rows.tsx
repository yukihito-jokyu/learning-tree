import { Badge } from "@learning-tree/ui/components/badge";
import { CornerDownRightIcon } from "@learning-tree/ui/icons/corner-down-right";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { RowLink } from "../app-shell/row-link";
import { videoBadge, videoMeta } from "./video-text";

// 行の札。状態を色だけでなく文字でも示す
const badges = {
  making: <Badge kind="warning">作成中</Badge>,
  failed: <Badge kind="destructive">失敗</Badge>,
} as const;

// 深さごとの左の余白（デザインの 18px ずつ）。深い派生も読めるよう、3段より深いものは3段と同じにする
const indentByDepth = ["pl-0", "pl-4.5", "pl-9", "pl-13.5"] as const;

function indentOf(depth: number): string {
  return indentByDepth[Math.min(depth, indentByDepth.length - 1)] ?? "pl-0";
}

function badgeOf(video: VideoResponse) {
  const badge = videoBadge(video);
  return badge === null ? undefined : badges[badge];
}

type VideoRowsProps = { projectId: string; videos: VideoResponse[] };

// 動画の一覧の行。親の下に派生を字下げして並べ、派生には印と、切り出した用語と時刻を添える。作成中と失敗は札で示す
export function VideoRows({ projectId, videos }: VideoRowsProps) {
  return (
    <ul className="flex flex-col">
      {videos.map((video) => (
        <li key={video.id}>
          <RowLink
            to="/projects/$projectId/videos/$videoId"
            params={{ projectId, videoId: video.id }}
            icon={video.depth > 0 ? <CornerDownRightIcon className="text-muted-foreground" /> : undefined}
            label={video.title}
            description={videoMeta(video)}
            aside={badgeOf(video)}
            className={`pr-0 ${indentOf(video.depth)}`}
          />
        </li>
      ))}
    </ul>
  );
}
