import type { ComponentProps } from "react";
import { useState } from "react";
import { DeletedVideos } from "./deleted-videos";
import { ProjectBandMap } from "./project-band-map";
import { useCollapsedBranch } from "./use-collapsed-branch";
import { useVideoRestore } from "./use-video-restore";
import { VideoDeleteDialog } from "./video-delete-dialog";
import { VideoExportDialog } from "./video-export-dialog";
import { VideoFixDialog } from "./video-fix-dialog";
import { VideoRenameDialog } from "./video-rename-dialog";
import { VideoReparentDialog } from "./video-reparent-dialog";

// マップの動画（bindings の VideoResponse）
type VideoResponse = ComponentProps<typeof ProjectBandMap>["videos"][number];

type ProjectMapProps = Omit<
  ComponentProps<typeof ProjectBandMap>,
  "onRename" | "onReparent" | "onExport" | "onFix" | "onDelete" | "onToggleBranch" | "onCollapseAll" | "branchError"
> & {
  projectId: string;
  // 手直しを保存した（再生の枠の HTML を読み直す）
  onFixed: (videoId: string) => void;
};

// プロジェクトの帯のマップと、帯の「…」から開くモーダル（ui.md の「動画のメニュー」。今は名前を変える・付け替える・書き出す・手直しする・削除する）と、
// マップの下の「削除した動画」と、枝の開き閉じ。削除の後の知らせの「元に戻す」と一覧の「元に戻す」は、同じ元に戻す判断を使う
export function ProjectMap({ projectId, onFixed, ...props }: ProjectMapProps) {
  const restore = useVideoRestore(projectId);
  const branches = useCollapsedBranch(projectId);
  const [renaming, setRenaming] = useState<VideoResponse | null>(null);
  const [reparenting, setReparenting] = useState<VideoResponse | null>(null);
  const [exporting, setExporting] = useState<VideoResponse | null>(null);
  const [fixing, setFixing] = useState<VideoResponse | null>(null);
  const [deleting, setDeleting] = useState<VideoResponse | null>(null);

  const closeDelete = () => {
    setDeleting(null);
  };

  return (
    <>
      <ProjectBandMap
        {...props}
        onRename={setRenaming}
        onReparent={setReparenting}
        onExport={setExporting}
        onFix={setFixing}
        onDelete={setDeleting}
        onToggleBranch={(video) => {
          void branches.toggle(video);
        }}
        onCollapseAll={() => {
          void branches.collapseAll();
        }}
        branchError={branches.errorText}
      />
      {renaming === null ? null : (
        <VideoRenameDialog
          // 読み直した一覧の新しい版で送る。一覧から消えた（削除された）ときも、誤りを見せるため開いたときの動画で開いておく
          video={props.videos.find((video) => video.id === renaming.id) ?? renaming}
          onClose={() => {
            setRenaming(null);
          }}
        />
      )}
      {reparenting === null ? null : (
        <VideoReparentDialog
          // 題を変えるときと同じく、読み直した一覧の新しい版で送り、一覧から消えたときは開いたときの動画で開いておく
          video={props.videos.find((video) => video.id === reparenting.id) ?? reparenting}
          videos={props.videos}
          onClose={() => {
            setReparenting(null);
          }}
        />
      )}
      {exporting === null ? null : (
        <VideoExportDialog
          video={exporting}
          onClose={() => {
            setExporting(null);
          }}
        />
      )}
      {fixing === null ? null : (
        <VideoFixDialog
          projectId={projectId}
          video={fixing}
          onSaved={onFixed}
          onClose={() => {
            setFixing(null);
          }}
        />
      )}
      {deleting === null ? null : (
        // 確かめは開いたときの動画のまま出す（消した後に一覧から消えても、閉じるまで題を出す）
        <VideoDeleteDialog video={deleting} onClose={closeDelete} onDeleted={closeDelete} onRestore={restore.restore} />
      )}
      <DeletedVideos projectId={projectId} restore={restore} />
    </>
  );
}
