import type { ComponentProps } from "react";
import { useState } from "react";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectBandMap } from "./project-band-map";
import { VideoDeleteDialog } from "./video-delete-dialog";
import { VideoRenameDialog } from "./video-rename-dialog";

type ProjectMapProps = Omit<ComponentProps<typeof ProjectBandMap>, "onRename" | "onDelete">;

// プロジェクトの帯のマップと、帯の「…」から開くモーダル（ui.md の「動画のメニュー」。今は名前を変えると削除する）
export function ProjectMap(props: ProjectMapProps) {
  const [renaming, setRenaming] = useState<VideoResponse | null>(null);
  const [deleting, setDeleting] = useState<VideoResponse | null>(null);

  const closeDelete = () => {
    setDeleting(null);
  };

  return (
    <>
      <ProjectBandMap {...props} onRename={setRenaming} onDelete={setDeleting} />
      {renaming === null ? null : (
        <VideoRenameDialog
          // 読み直した一覧の新しい版で送る。一覧から消えた（削除された）ときも、誤りを見せるため開いたときの動画で開いておく
          video={props.videos.find((video) => video.id === renaming.id) ?? renaming}
          onClose={() => {
            setRenaming(null);
          }}
        />
      )}
      {deleting === null ? null : (
        // 確かめは開いたときの動画のまま出す（消した後に一覧から消えても、閉じるまで題を出す）
        <VideoDeleteDialog video={deleting} onClose={closeDelete} onDeleted={closeDelete} />
      )}
    </>
  );
}
