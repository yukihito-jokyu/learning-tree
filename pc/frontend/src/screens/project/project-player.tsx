import { useState } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import type {
  ProjectResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { formatPlayTime } from "./use-video-player";
import type { VideoPlayer as Player } from "./use-video-player";
import { cuttable, parentChangedText } from "./video-cut-fields";
import { VideoCutDialog } from "./video-cut-dialog";
import { VideoPlayer } from "./video-player";

export type ProjectPlayerProps = {
  project: ProjectResponse;
  player: Player;
  // 開いている動画。無ければ undefined
  video: VideoResponse | undefined;
};

// 開いている切り出しのモーダルの、切り出し元と時刻の初めの値
type CutOpen = { video: VideoResponse; startMs: number };

// 再生の枠と、その横の「ここから切り出す」（ui.md の「ツリー」の「切り出し点から「ここから切り出す」」。デザインの
// BandMapD.dc.html の再生の枠の横の主ボタン）。開いている完了の動画の、再生している時刻から派生を頼めるようにする
export function ProjectPlayer({ project, player, video }: ProjectPlayerProps) {
  const [cut, setCut] = useState<CutOpen | null>(null);
  // 切り出し元が変わって頼めずに閉じたか。次に開くまで、ボタンの下に示す
  const [parentChanged, setParentChanged] = useState(false);
  const canCut = cuttable(video);

  return (
    <div className="flex items-start gap-4">
      <VideoPlayer player={player} video={video} />
      <aside aria-label="ここから切り出す" className="flex w-64 shrink-0 flex-col gap-3">
        <p className="text-label text-muted-foreground">
          {canCut
            ? `${formatPlayTime(player.positionMs)} に出てきた用語から、派生の動画を作ります。`
            : "完了した動画を再生すると、その時刻から派生の動画を作れます。"}
        </p>
        <Button
          disabled={!canCut}
          onClick={() => {
            if (cuttable(video)) {
              setParentChanged(false);
              setCut({ video, startMs: player.positionMs });
            }
          }}
        >
          ここから切り出す
        </Button>
        {parentChanged ? (
          <Banner kind="warning" title={parentChangedText.title} description={parentChangedText.description} />
        ) : null}
      </aside>
      {cut === null ? null : (
        <VideoCutDialog
          project={project}
          parent={{ id: cut.video.id, title: cut.video.title, durationMs: cut.video.durationMs }}
          startMs={Math.min(cut.startMs, cut.video.durationMs - 1)}
          onClose={() => {
            setCut(null);
          }}
          onParentChanged={() => {
            setCut(null);
            setParentChanged(true);
          }}
        />
      )}
    </div>
  );
}
