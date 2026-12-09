import { Dialog } from "@learning-tree/ui/components/dialog";

type UnpublishDialogProps = {
  open: boolean;
  projectName: string;
  pending: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

// 公開をやめる確かめ（デザインの Publish.dc.html の「公開をやめますか」のモーダル）。開くと「やめる」へ先に移る（ui.md のフォーカス）
export function UnpublishDialog({ open, projectName, pending, onConfirm, onCancel }: UnpublishDialogProps) {
  return (
    <Dialog
      open={open}
      title="公開をやめますか"
      confirmLabel="公開をやめる"
      confirmVariant="destructive"
      pending={pending}
      onConfirm={onConfirm}
      onCancel={onCancel}
    >
      「{projectName}」のページが見られなくなります。リンクを知っている人も開けません。動画は消えません。
    </Dialog>
  );
}
