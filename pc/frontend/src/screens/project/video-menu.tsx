import { Menu, MenuItem } from "@learning-tree/ui/components/menu";
import { EllipsisIcon } from "@learning-tree/ui/icons/ellipsis";
import { PencilIcon } from "@learning-tree/ui/icons/pencil";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 帯の上の行の「…」（ui.md の「動画のメニュー」）。項目は、作った操作（名前を変える）だけを出す。
// 一覧は帯のマップの決まり（BandMapLane.menu）どおり「…」の左にそろえて右へ開く
export function VideoMenu({ video, onRename }: { video: VideoResponse; onRename: (video: VideoResponse) => void }) {
  return (
    <Menu align="start" label={`${video.title}のメニュー`} icon={<EllipsisIcon />}>
      <MenuItem
        icon={<PencilIcon />}
        onClick={() => {
          onRename(video);
        }}
      >
        名前を変える
      </MenuItem>
    </Menu>
  );
}
