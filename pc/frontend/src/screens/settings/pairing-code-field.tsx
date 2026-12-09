import { Button } from "@learning-tree/ui/components/button";
import { PlusIcon } from "@learning-tree/ui/icons/plus";
import { PairingCodeDialog } from "./pairing-code-dialog";
import { usePairingCode } from "./use-pairing-code";

type PairingCodeFieldProps = {
  // 取り次ぎ役とつながっているか。つながっていなければ、コードを作れないことを示して押せなくする（設計書の設定の表示状態）
  connected: boolean;
};

// 設定の「スマホから頼む」の「端末を追加する」と、押すと開く「スマホをつなぐ」の窓（デザインの Settings.dc.html）
export function PairingCodeField({ connected }: PairingCodeFieldProps) {
  const { open, view, start, recreate, close, pairedCloseRef } = usePairingCode();
  return (
    <div className="flex flex-col items-start gap-2">
      <Button
        variant="outline"
        disabled={!connected}
        aria-describedby={connected ? undefined : "pairing-code-offline"}
        onClick={start}
      >
        <PlusIcon className="size-5" />
        端末を追加する
      </Button>
      {connected ? null : (
        <p id="pairing-code-offline" className="text-label text-muted-foreground">
          取り次ぎ役とつながると、つなぎ込みのコードを作れます。
        </p>
      )}
      <PairingCodeDialog
        open={open}
        view={view}
        onRecreate={recreate}
        onClose={close}
        pairedCloseRef={pairedCloseRef}
      />
    </div>
  );
}
