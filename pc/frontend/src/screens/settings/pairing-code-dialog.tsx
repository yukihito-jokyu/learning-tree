import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { formatPairingCode } from "./use-pairing-code";
import type { PairingCodeView } from "./use-pairing-code";

type PairingCodeDialogProps = {
  open: boolean;
  view: PairingCodeView;
  onRecreate: () => void;
  onClose: () => void;
};

// 「スマホをつなぐ」の窓（デザインの Settings.dc.html の端末をつなぐ）。手順とコードと期限までの残りを示し、
// 「コードを作り直す」と「やめる」を置く。つながった後の知らせは、スマホからつなぐ issue（#75）で足す。
// 元に戻せない操作の確かめではないので、role=dialog の FormDialog にする。Esc でもやめる
export function PairingCodeDialog({ open, view, onRecreate, onClose }: PairingCodeDialogProps) {
  const body = () => {
    if (view.kind === "creating") {
      return (
        <p className="flex items-center gap-2 text-label">
          <LoaderCircleIcon className="size-4.5 motion-safe:animate-spin" />
          コードを作っています。
        </p>
      );
    }
    if (view.kind === "failed") {
      return <Banner kind="destructive" title={view.error.title} description={view.error.description} />;
    }
    if (view.kind === "expired") {
      return (
        <Banner
          kind="warning"
          title="コードの期限が切れました。"
          description="「コードを作り直す」を押してください。"
        />
      );
    }
    return (
      <>
        <div className="flex flex-col items-center gap-1.5 rounded-lg bg-background p-4.5">
          <span className="text-title font-bold tracking-widest">{formatPairingCode(view.code)}</span>
          <span className="text-label text-muted-foreground">あと{view.minutesLeft}分で切れます。</span>
        </div>
        <p className="flex items-center gap-2 text-label text-muted-foreground">
          <LoaderCircleIcon className="size-4.5 motion-safe:animate-spin" />
          スマホからの入力を待っています。
        </p>
      </>
    );
  };

  return (
    <FormDialog open={open} title="スマホをつなぐ" onClose={onClose} className="max-w-120">
      <div className="flex flex-col gap-4">
        <ol className="flex list-decimal flex-col gap-1.5 pl-5 text-body">
          <li>スマホで学習ツリーのアプリを開き、「PCとつなぐ」を押します。</li>
          <li>次のコードを入れます。</li>
        </ol>
        {/* コードと、作れなかった・期限が来たことは、変わったら読み上げる */}
        <output className="flex flex-col gap-4">{body()}</output>
        <div className="flex justify-end gap-2">
          <Button variant="outline" disabled={view.kind === "creating"} onClick={onRecreate}>
            コードを作り直す
          </Button>
          <Button variant="outline" onClick={onClose}>
            やめる
          </Button>
        </div>
      </div>
    </FormDialog>
  );
}
