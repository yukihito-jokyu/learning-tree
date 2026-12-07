import { Banner } from "@learning-tree/ui/components/banner";
import { Dialog } from "@learning-tree/ui/components/dialog";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { deleteText, useVideoDelete } from "./use-video-delete";
import type { RestoreTarget } from "./use-video-restore";

type VideoDeleteDialogProps = {
  video: VideoResponse;
  // 「やめる」と Esc で呼ぶ
  onClose: () => void;
  // 削除できたときに呼ぶ
  onDeleted: () => void;
  // 削除の後の知らせの「元に戻す」で呼ぶ
  onRestore: (target: RestoreTarget) => void;
};

// 動画の削除の確かめ（デザインの BandMapD.dc.html の「削除の確認」）。Esc・「やめる」で閉じ、開く前の「…」へフォーカスが戻る。
// 判断は use-video-delete.ts
export function VideoDeleteDialog({ video, onClose, onDeleted, onRestore }: VideoDeleteDialogProps) {
  const {
    counting,
    descendantCount,
    bannerText,
    blocked,
    focusFirstButton,
    focusError,
    confirm,
    pending,
    confirmDisabled,
  } = useVideoDelete(video, onDeleted, onRestore);

  const banner = () => {
    if (bannerText === null) {
      return null;
    }
    if (blocked) {
      return (
        <div ref={focusFirstButton}>
          <Banner kind="destructive" {...bannerText} />
        </div>
      );
    }
    return (
      <div ref={focusError} tabIndex={-1} className="outline-none">
        <Banner kind="destructive" {...bannerText} />
      </div>
    );
  };

  const body = () => {
    if (counting) {
      return <p className="text-muted-foreground">一緒に消える派生の本数を数えています。</p>;
    }
    return descendantCount === undefined ? null : <p>{deleteText(descendantCount)}</p>;
  };

  return (
    <Dialog
      open
      title={`「${video.title}」を削除しますか`}
      confirmLabel="削除する"
      confirmVariant="destructive"
      pending={pending}
      confirmDisabled={confirmDisabled}
      onConfirm={confirm}
      onCancel={onClose}
    >
      <div className="flex flex-col gap-3">
        {banner()}
        {body()}
      </div>
    </Dialog>
  );
}
