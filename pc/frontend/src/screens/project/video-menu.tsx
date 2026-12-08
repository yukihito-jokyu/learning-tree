import { Menu, MenuItem, MenuSeparator } from "@learning-tree/ui/components/menu";
import { Tooltip } from "@learning-tree/ui/components/tooltip";
import { DownloadIcon } from "@learning-tree/ui/icons/download";
import { EllipsisIcon } from "@learning-tree/ui/icons/ellipsis";
import { FileTextIcon } from "@learning-tree/ui/icons/file-text";
import { GitBranchIcon } from "@learning-tree/ui/icons/git-branch";
import { PencilIcon } from "@learning-tree/ui/icons/pencil";
import { Trash2Icon } from "@learning-tree/ui/icons/trash-2";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

type VideoMenuProps = {
  video: VideoResponse;
  onRename: (video: VideoResponse) => void;
  onReparent: (video: VideoResponse) => void;
  onExport: (video: VideoResponse) => void;
  onFix: (video: VideoResponse) => void;
  onDelete: (video: VideoResponse) => void;
};

// 帯の上の行の「…」（ui.md の「動画のメニュー」）。項目は、作った操作（名前を変える・付け替える・書き出す・削除する）だけを出す。
// 付け替えるは完了の派生だけに出す（設計書の「切り出し元を付け替える」は ready の派生だけを受ける）。文と並びはデザインのとおり。
// 書き出すは完了の動画だけに出す（設計書の「書き出しを頼む」は ready の動画だけを受ける）。
// 手直しするも完了の動画だけに出す（設計書の「手直しを保存する（画面で直す）」は ready の動画だけを受ける）。デザインに手直しの
// 項目が無いので、文は「手直しする」にして書き出すの下に置く。
// 削除はデザインのとおり区切りの下に危ない操作の色で置く。
// 一覧は帯のマップの決まり（BandMapLane.menu）どおり「…」の左にそろえて右へ開く。
// 「…」はアイコンだけなので、Menu の名前と同じ文の Tooltip で包む（rules 10.4）。吹き出しは一覧と同じく「…」の下に、
// 左端をそろえて出す
export function VideoMenu({ video, onRename, onReparent, onExport, onFix, onDelete }: VideoMenuProps) {
  const label = `${video.title}のメニュー`;
  return (
    <Tooltip label={label} side="bottom" align="start">
      <Menu align="start" label={label} icon={<EllipsisIcon />}>
        <MenuItem
          icon={<PencilIcon />}
          onClick={() => {
            onRename(video);
          }}
        >
          名前を変える
        </MenuItem>
        {video.parentVideoId !== null && video.state === "ready" ? (
          <MenuItem
            icon={<GitBranchIcon />}
            onClick={() => {
              onReparent(video);
            }}
          >
            別の動画に付け替える
          </MenuItem>
        ) : null}

        {video.state === "ready" ? (
          <MenuItem
            icon={<DownloadIcon />}
            onClick={() => {
              onExport(video);
            }}
          >
            MP4・PowerPointを書き出す
          </MenuItem>
        ) : null}
        {video.state === "ready" ? (
          <MenuItem
            icon={<FileTextIcon />}
            onClick={() => {
              onFix(video);
            }}
          >
            手直しする
          </MenuItem>
        ) : null}
        <MenuSeparator />
        <MenuItem
          destructive
          icon={<Trash2Icon />}
          onClick={() => {
            onDelete(video);
          }}
        >
          削除する
        </MenuItem>
      </Menu>
    </Tooltip>
  );
}
