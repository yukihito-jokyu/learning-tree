import type { ComponentProps } from "react";
import { useState } from "react";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectBandMap } from "./project-band-map";
import { VideoRenameDialog } from "./video-rename-dialog";

type ProjectMapProps = Omit<ComponentProps<typeof ProjectBandMap>, "onRename">;

// プロジェクトの帯のマップと、帯の「…」から開くモーダル（ui.md の「動画のメニュー」。今は名前を変えるだけ）
export function ProjectMap(props: ProjectMapProps) {
  const [renaming, setRenaming] = useState<VideoResponse | null>(null);

  return (
    <>
      <ProjectBandMap {...props} onRename={setRenaming} />
      {renaming === null ? null : (
        <VideoRenameDialog
          // 読み直した一覧の新しい版で送る。一覧から消えた（削除された）ときも、誤りを見せるため開いたときの動画で開いておく
          video={props.videos.find((video) => video.id === renaming.id) ?? renaming}
          onClose={() => {
            setRenaming(null);
          }}
        />
      )}
    </>
  );
}
