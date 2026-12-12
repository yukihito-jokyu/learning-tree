import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { FormDialog } from "@learning-tree/ui/components/form-dialog";
import { CheckIcon } from "@learning-tree/ui/icons/check";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { formatPairingCode } from "./use-pairing-code";
import type { PairingCodeView } from "./use-pairing-code";

type PairingCodeDialogProps = {
  open: boolean;
  view: PairingCodeView;
  onRecreate: () => void;
  onClose: () => void;
  // つながった後の「閉じる」の ref（フォーカスを移す。use-pairing-code.ts）
  pairedCloseRef: (element: HTMLButtonElement | null) => void;
};

// 読み上げる範囲の見た目。コードは囲みの中で中央に、つながったときは印と文を中央に並べる
function outputClass(view: PairingCodeView): string {
  if (view.kind === "issued") {
    return "flex flex-col items-center gap-1.5";
  }
  if (view.kind === "paired") {
    return "flex flex-col items-center gap-2.5 text-center";
  }
  return "flex flex-col gap-4";
}

// 「スマホをつなぐ」の窓（デザインの Settings.dc.html の端末をつなぐ）。手順とコードと期限までの残りを示し、
// 「コードを作り直す」と「やめる」を置く。スマホがつながったら、デザインの pairDone の「<名前>とつながりました」と
// 「閉じる」に変える。題は FormDialog の上に出すので、デザインの印は題の下に置く。つながったことも同じ読み上げる範囲で知らせる。
// 元に戻せない操作の確かめではないので、role=dialog の FormDialog にする。Esc でもやめる
export function PairingCodeDialog({ open, view, onRecreate, onClose, pairedCloseRef }: PairingCodeDialogProps) {
  const body = () => {
    if (view.kind === "paired") {
      return (
        <>
          <CircleCheckIcon className="size-11 text-success" />
          <span className="sr-only">{view.name}とつながりました。</span>
          <span className="text-body">このスマホから、派生の依頼を送れます。届いた依頼は作成キューに入ります。</span>
        </>
      );
    }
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
        <span className="text-title font-bold tracking-widest">{formatPairingCode(view.code)}</span>
        {view.recreated && (
          <span className="inline-flex items-center gap-1 text-label font-bold text-success">
            <CheckIcon className="size-4.5" />
            コードを作り直しました。
          </span>
        )}
      </>
    );
  };

  return (
    <FormDialog
      open={open}
      title={view.kind === "paired" ? `${view.name}とつながりました` : "スマホをつなぐ"}
      onClose={onClose}
      className="max-w-120"
    >
      <div className="flex flex-col gap-4">
        {view.kind !== "paired" && (
          <ol className="flex list-decimal flex-col gap-1.5 pl-5 text-body">
            <li>スマホで学習ツリーのアプリを開き、「設定」を開きます。</li>
            <li>「PC」に次のコードを入れ、「つなぐ」を押します。</li>
          </ol>
        )}
        {/* コードと、作れなかった・期限が来たことは、変わったら読み上げる。残りの分は毎分変わるので、読み上げる範囲の外に置く。
            読み上げる範囲を作り直さないよう、包む要素は状態によらず同じにし、コードのときだけ囲みの見た目にする */}
        <div
          className={
            view.kind === "issued"
              ? "flex flex-col items-center gap-1.5 rounded-lg bg-background p-4.5"
              : "flex flex-col gap-4"
          }
        >
          <output className={outputClass(view)}>{body()}</output>
          {view.kind === "issued" && (
            <span className="text-label text-muted-foreground">あと{view.minutesLeft}分で切れます。</span>
          )}
        </div>
        {view.kind === "issued" && (
          <p className="flex items-center gap-2 text-label text-muted-foreground">
            <LoaderCircleIcon className="size-4.5 motion-safe:animate-spin" />
            スマホからの入力を待っています。
          </p>
        )}
        {view.kind === "paired" ? (
          <div className="flex justify-end gap-2">
            <Button ref={pairedCloseRef} onClick={onClose}>
              閉じる
            </Button>
          </div>
        ) : (
          <div className="flex justify-end gap-2">
            <Button variant="outline" disabled={view.kind === "creating"} onClick={onRecreate}>
              コードを作り直す
            </Button>
            <Button variant="outline" onClick={onClose}>
              やめる
            </Button>
          </div>
        )}
      </div>
    </FormDialog>
  );
}
