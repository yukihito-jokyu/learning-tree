import { Menu, MenuItem, MenuSeparator } from "@learning-tree/ui/components/menu";
import { Tooltip } from "@learning-tree/ui/components/tooltip";
import { EllipsisIcon } from "@learning-tree/ui/icons/ellipsis";
import { PencilIcon } from "@learning-tree/ui/icons/pencil";
import { Trash2Icon } from "@learning-tree/ui/icons/trash-2";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

type VideoMenuProps = {
  video: VideoResponse;
  onRename: (video: VideoResponse) => void;
  onDelete: (video: VideoResponse) => void;
};

// 帯の上の行の「…」（ui.md の「動画のメニュー」）。項目は、作った操作（名前を変える・削除する）だけを出す。
// 削除はデザインのとおり区切りの下に危ない操作の色で置く。
// 一覧は帯のマップの決まり（BandMapLane.menu）どおり「…」の左にそろえて右へ開く。
// 「…」はアイコンだけなので、Menu の名前と同じ文の Tooltip で包む（rules 10.4）。帯の上の行の箱（foreignObject）は
// 上で切れるので、吹き出しは下に出し、一覧と同じく「…」の左にそろえて右へ出す
export function VideoMenu({ video, onRename, onDelete }: VideoMenuProps) {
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
