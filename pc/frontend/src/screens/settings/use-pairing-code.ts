import { useState, useSyncExternalStore } from "react";
import { getClock, subscribeClock, subscribeNothing } from "../../clock";
import { errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useCreatePairingCodeMutation } from "../../queries/pairing-code";

const minuteMs = 60_000;
// コードを空けて示す位置（6けたを3けたずつ）
const pairingCodeGroupLength = 3;

// 窓に出す中身。作っている・作った（コードと期限までの残りの分と、作り直したコードか）・期限が来た・作れなかった
export type PairingCodeView =
  | { kind: "creating" }
  | { kind: "issued"; code: string; minutesLeft: number; recreated: boolean }
  | { kind: "expired" }
  | { kind: "failed"; error: ErrorText };

// 期限までの残りを、切り上げた分で返す（設計書の「コードは期限までの残りを分で示す」）。期限と等しいときは期限切れ
export function minutesLeft(expiresAt: number, now: number): number {
  return Math.ceil((expiresAt - now) / minuteMs);
}

// 6けたのコードを、読みやすいように3けたずつ空けて示す（デザインの「482 913」）
export function formatPairingCode(code: string): string {
  return `${code.slice(0, pairingCodeGroupLength)} ${code.slice(pairingCodeGroupLength)}`;
}

// 設定の「端末を追加する」の判断。押すと窓を開いてコードを作り、「コードを作り直す」で作り直す（前のコードは取り次ぎ役が無効にする）。
// 残りの分は1秒ごとに進む時計で数え直す。期限が来たら作り直しを促す。閉じると答えを捨てる
export function usePairingCode() {
  const [open, setOpen] = useState(false);
  const [recreated, setRecreated] = useState(false);
  const mutation = useCreatePairingCodeMutation();
  const issued = open ? mutation.data : undefined;
  const now = useSyncExternalStore(issued === undefined ? subscribeNothing : subscribeClock, getClock);

  const view = (): PairingCodeView => {
    if (mutation.isPending || (mutation.data === undefined && mutation.error === null)) {
      return { kind: "creating" };
    }
    if (mutation.error !== null) {
      return { kind: "failed", error: errorMessage(mutation.error) };
    }
    if (issued === undefined || issued.expiresAt <= now) {
      return { kind: "expired" };
    }
    return { kind: "issued", code: issued.code, minutesLeft: minutesLeft(issued.expiresAt, now), recreated };
  };

  const start = () => {
    setOpen(true);
    setRecreated(false);
    mutation.mutate();
  };

  // 作り直せたら、デザインの「コードを作り直しました」を窓の中に示す（似た数字に替わっても作り直せたと分かるように）。
  // 窓は showModal で開くので、窓の外の通知は覆いの下になり、押せず読み上げられない。そのため窓の中の読み上げる範囲に出す
  const recreate = () => {
    setRecreated(false);
    mutation.mutate(undefined, {
      onSuccess: () => {
        setRecreated(true);
      },
    });
  };

  const close = () => {
    setOpen(false);
    setRecreated(false);
    mutation.reset();
  };

  return { open, view: view(), start, recreate, close };
}
