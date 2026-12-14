import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import { formatDate, formatTime } from "@learning-tree/ui/lib/format";
import type { DeviceResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useUnpairDeviceMutation } from "../../queries/device";

// 一覧の行の2行目。そのスマホが作った最後の依頼の日時（人が決めた（2026-12-14、#341 の質問で答えた））、まだ無ければつないだ日にする
// （人が決めた（2026-12-09、PR #258 の質問で答えた））。一覧やキューを読んだだけの時刻は出さない
export function deviceMeta(device: DeviceResponse): string {
  if (device.lastRequestedAt !== null) {
    return `最後の依頼 ${formatDate(device.lastRequestedAt)} ${formatTime(device.lastRequestedAt)}`;
  }
  return `${formatDate(device.pairedAt)}につなぎました`;
}

// 外した結果の知らせ。取り次ぎ役へ届かなかったときは、次につながったときに中核が送り直す（人が決めた（2026-12-09、PR #258 の質問で答えた））
function unpairedMessage(name: string, result: { already: boolean; relaySynced: boolean }): string {
  if (result.already) {
    return `${name}は既に外してあります`;
  }
  if (!result.relaySynced) {
    return `${name}を外しました。取り次ぎ役には、次につながったときに伝えます`;
  }
  return `${name}を外しました`;
}

// 設定のつないだスマホの一覧の判断（ui.md の「設定」の、つないだスマホの一覧と名前を変える・外す）。外すのは確かめの窓の後で、
// 結果は Toast で知らせ、誤りは一覧の上の Banner に1つだけ出す。外した行は一覧から無くなるので、窓を閉じたら一覧へフォーカスを移す。
// 名前を変える窓を開いているスマホも持つ（窓の中の判断は use-device-rename.ts）
export function useDeviceList() {
  const [unpairing, setUnpairing] = useState<DeviceResponse | null>(null);
  const [renaming, setRenaming] = useState<DeviceResponse | null>(null);
  const [banner, setBanner] = useState<ErrorText | null>(null);
  const mutation = useUnpairDeviceMutation();
  const list = useRef<HTMLUListElement | null>(null);

  const unpair = async () => {
    if (unpairing === null) {
      return;
    }
    setBanner(null);
    try {
      const result = await mutation.mutateAsync({ deviceId: unpairing.id });
      showToast({ message: unpairedMessage(unpairing.name, result) });
    } catch (error) {
      setBanner(errorMessage(error));
    }
    flushSync(() => {
      setUnpairing(null);
    });
    list.current?.focus();
  };

  return {
    banner,
    unpairing,
    openUnpair: (device: DeviceResponse) => {
      setBanner(null);
      setUnpairing(device);
    },
    closeUnpair: () => {
      setUnpairing(null);
    },
    unpair,
    unpairPending: mutation.isPending,
    renaming,
    openRename: (device: DeviceResponse) => {
      setBanner(null);
      setRenaming(device);
    },
    closeRename: () => {
      setRenaming(null);
    },
    listRef: (element: HTMLUListElement | null) => {
      list.current = element;
    },
  };
}
