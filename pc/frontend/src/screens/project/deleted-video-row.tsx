import { Button } from "@learning-tree/ui/components/button";
import { formatDate, formatTime } from "@learning-tree/ui/lib/format";
import type { DeletedVideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { RestoreTarget } from "./use-video-restore";

type DeletedVideoRowProps = {
  item: DeletedVideoResponse;
  // このまとまりを戻している間
  pending: boolean;
  // ほかのまとまりを戻している間も押せなくする
  disabled: boolean;
  onRestore: (target: RestoreTarget) => void;
};

// 行の補足。一緒に削除した派生の本数と、元に戻せる期限（この時刻より前なら戻せる）
function deletedCaption(item: DeletedVideoResponse): string {
  const deadline = `${formatDate(item.restoreDeadline)} ${formatTime(item.restoreDeadline)}まで元に戻せます`;
  return item.descendantCount > 0 ? `派生${item.descendantCount}本も一緒に削除・${deadline}` : deadline;
}

// 「削除した動画」の1行。削除した動画の題と補足と「元に戻す」を出す。読み上げでは行ごとに題の入ったボタンの名前にする
export function DeletedVideoRow({ item, pending, disabled, onRestore }: DeletedVideoRowProps) {
  return (
    <li className="flex min-h-14 items-center gap-3 border-t border-border px-4.5 py-2 first:border-t-0">
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-body font-bold">{item.title}</span>
        <span className="truncate text-caption text-muted-foreground">{deletedCaption(item)}</span>
      </span>
      <Button
        variant="outline"
        aria-label={`「${item.title}」を元に戻す`}
        pending={pending}
        disabled={disabled}
        onClick={() => {
          onRestore({ deleteGroupId: item.deleteGroupId, title: item.title });
        }}
      >
        元に戻す
      </Button>
    </li>
  );
}
