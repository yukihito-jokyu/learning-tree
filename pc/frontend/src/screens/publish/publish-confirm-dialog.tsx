import { Dialog } from "@learning-tree/ui/components/dialog";

type PublishConfirmDialogProps = {
  open: boolean;
  projectName: string;
  // 載せる範囲の文（「すべての動画」か、選んだ元の動画の題を並べたもの）
  scopeText: string;
  viewer: string;
  // 公開リンク。まだ公開ページが無ければ空で、行を出さない（slug は「公開する」で初めて作るため）
  pageUrl: string;
  pending: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

// 確かめの1行（デザインの左の名前と右の太字の値）
function ConfirmRow({ label, value }: { label: string; value: string }) {
  return (
    <span className="flex gap-2">
      <span className="w-21 shrink-0 text-muted-foreground">{label}</span>
      <span className="font-bold break-all">{value}</span>
    </span>
  );
}

// 公開の確かめ（デザインの Publish.dc.html の「公開する」のモーダル）。開くと「やめる」へ先に移る（ui.md のフォーカス）
export function PublishConfirmDialog({
  open,
  projectName,
  scopeText,
  viewer,
  pageUrl,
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
      <span className="flex flex-col gap-3.5">
        <span>公開すると、次の内容で見るだけのページができます。</span>
        <span className="flex flex-col gap-2 rounded-md bg-background px-3.5 py-3 text-label">
          <ConfirmRow label="載せる動画" value={scopeText} />
          <ConfirmRow
            label="見られる人"
            value={viewer === "passphrase" ? "合言葉を知っている人" : "リンクを知っている人"}
          />
          {pageUrl === "" ? null : <ConfirmRow label="リンク" value={pageUrl} />}
        </span>
        <span className="text-caption">作成中の動画は載りません。あとで増えた動画は「反映する」で載せます。</span>
      </span>
    </Dialog>
  );
}
