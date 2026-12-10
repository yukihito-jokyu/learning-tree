import { Badge } from "@learning-tree/ui/components/badge";
import { ListRow } from "@learning-tree/ui/components/list-row";
import { CornerDownRightIcon } from "@learning-tree/ui/icons/corner-down-right";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { RowLink } from "../app-shell/row-link";
import { videoMeta } from "../project/video-text";
import { cuttable } from "./request-time";

// 深さごとの左の余白（動画の一覧と同じ）
const indentByDepth = ["pl-0", "pl-4.5", "pl-9", "pl-13.5"] as const;

function indentOf(depth: number): string {
  return indentByDepth[Math.min(depth, indentByDepth.length - 1)] ?? "pl-0";
}

// 切り出せない動画の札。作成中・失敗のほかは、完了でない（作り直しなど）ことを示す（人が決めた（2026-12-10、PR #270 の質問で答えた））
function badgeOf(video: VideoResponse) {
  if (video.state === "making") {
    return <Badge kind={video.failed ? "destructive" : "warning"}>{video.failed ? "失敗" : "作成中"}</Badge>;
  }
  return <Badge>選べません</Badge>;
}

type VideoPickRowsProps = { projectId: string; videos: VideoResponse[] };

// 派生を頼む動画の行。親の下に派生を字下げして並べ、切り出せる（完了の）動画を選ぶと頼む画面へ戻る。切り出せない動画は押せない
// （デザインの作成中の行の disabled）
export function VideoPickRows({ projectId, videos }: VideoPickRowsProps) {
  return (
    <ul className="flex flex-col">
      {videos.map((video) => {
        const icon = video.depth > 0 ? <CornerDownRightIcon className="text-muted-foreground" /> : undefined;
        const className = `pr-0 ${indentOf(video.depth)}`;
        return (
          <li key={video.id}>
            {cuttable(video) ? (
              <RowLink
                to="/request"
                search={{ kind: "derive", projectId, videoId: video.id }}
                icon={icon}
                label={video.title}
                description={videoMeta(video)}
                className={className}
              />
            ) : (
              <ListRow
                aria-disabled="true"
                icon={icon}
                label={video.title}
                description={videoMeta(video)}
                aside={badgeOf(video)}
                className={`${className} pointer-events-none opacity-50`}
              />
            )}
          </li>
        );
      })}
    </ul>
  );
}
