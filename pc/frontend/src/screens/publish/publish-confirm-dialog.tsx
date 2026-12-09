import { Dialog } from "@learning-tree/ui/components/dialog";

type PublishConfirmDialogProps = {
  open: boolean;
  projectName: string;
  // 載せる範囲の文（「すべての動画」か、選んだ元の動画の題を並べたもの）
  scopeText: string;
  viewer: string;
  pending: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

// 公開の確かめ（デザインの Publish.dc.html の「公開する」のモーダル）。開くと「やめる」へ先に移る（ui.md のフォーカス）
export function PublishConfirmDialog({
  open,
  projectName,
  scopeText,
  viewer,
  pending,
  onConfirm,
  onCancel,
}: PublishConfirmDialogProps) {
  return (
    <Dialog
      open={open}
      title={`「${projectName}」を公開する`}
      confirmLabel="公開する"
      pending={pending}
      onConfirm={onConfirm}
      onCancel={onCancel}
    >
      <span className="flex flex-col gap-2">
        <span>公開すると、次の内容で見るだけのページができます。</span>
        <span>{`載せる動画：${scopeText}`}</span>
        <span>{`見られる人：${viewer === "passphrase" ? "合言葉を知っている人" : "リンクを知っている人"}`}</span>
        <span>作成中の動画は載りません。あとで増えた動画は「反映する」で載せます。</span>
      </span>
    </Dialog>
  );
}
