import { useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useCancelRequestMutation, useRetryRequestMutation } from "../../queries/request";
import type { QueueRow } from "./queue-rows";

// キューの画面で選んだ依頼の、下から出る枠の判断（ui.md の「スマホアプリ キューと設定」の「取り消す、もう一度試す」と
// 「作成中の依頼の取り消しは、PCと同じく確認してから送る」）。部品はこの答えを見せるだけ。
// 依頼を選び直すと作り直す（使う側が key に依頼の ID を渡す）

export type QueueSheetOptions = {
  // 作成キューを読み直した今の行。読み直して一覧から消えたら undefined
  row: QueueRow | undefined;
  // 取り消せた・もう一度試せたときに枠を閉じる
  onClose: () => void;
};

// 状態が変わっていて取り消せなかったときの文（PC の作成キューの画面と同じ）
const stateConflictText: ErrorText = {
  title: "状態が変わりました。",
  description: "作成キューを読み直しました。完了した依頼と取り消した依頼は取り消せません。",
};

// もう一度試すで、その依頼の作成の AI がつながっていなかったときの文。頼む画面の AGENT_OFFLINE は「選んだAI」の文なので、
// キューの画面では依頼の AI と分かる文にする（人が決めた（2026-12-10、PR #276 の質問で答えた））
const retryAgentOfflineText: ErrorText = {
  title: "この依頼のAIがPCでつながっていません。",
  description: "PCで作成のAIをつないでから、もう一度お試しください。",
};

// 確かめの本文。作成中は、作りかけの場面が消えることを先に伝える（PC の作成キューの画面と同じ）
function cancelText(state: string): string {
  return state === "running" ? "作りかけの場面は消えます。元に戻せません。" : "キューから外します。元に戻せません。";
}

// 取り消した後の知らせ。取り消し中は、止まってから取り消し済みになることを伝える（PC の作成キューの画面と同じ）
function canceledToast(state: string, title: string): string {
  return state === "canceling"
    ? `「${title}」の取り消しを始めました。作成が止まると取り消し済みになります`
    : `「${title}」の依頼を取り消しました`;
}

export function useQueueSheet({ row, onClose }: QueueSheetOptions) {
  // 取り消しの確かめを出しているか（デザインの枠の中の「この依頼を取り消しますか。」）
  const [confirming, setConfirming] = useState(false);
  const [failure, setFailure] = useState<ErrorText | null>(null);
  // 最後に見えた行。読み直して一覧から消えても（PC で完了・取り消し済みになった、依頼が無くなった）、枠を残して
  // 無くなったこと・断られたことを帯で示すために持つ。描画の中で、今の行が変わったときだけ置き直す（useEffect を使わない）
  // （枠を残して帯で示すことは人が決めた（2026-12-10、PR #276 の質問で答えた））
  const [last, setLast] = useState(row);
  if (row !== undefined && JSON.stringify(row) !== JSON.stringify(last)) {
    setLast(row);
  }
  const shown = row ?? last;
  const cancelMutation = useCancelRequestMutation();
  const retryMutation = useRetryRequestMutation();

  const cancel = async () => {
    if (shown === undefined) {
      return;
    }
    try {
      const out = await cancelMutation.mutateAsync({ requestId: shown.id });
      showToast({ message: canceledToast(out?.state ?? "", shown.title) });
      onClose();
    } catch (error) {
      setConfirming(false);
      setFailure(errorCode(error) === "STATE_CONFLICT" ? stateConflictText : errorMessage(error));
    }
  };

  const retry = async () => {
    if (shown === undefined) {
      return;
    }
    setFailure(null);
    try {
      await retryMutation.mutateAsync({ requestId: shown.id });
      showToast({ message: `「${shown.title}」をもう一度キューに入れました` });
      onClose();
    } catch (error) {
      setFailure(errorCode(error) === "AGENT_OFFLINE" ? retryAgentOfflineText : errorMessage(error));
    }
  };

  const pending = cancelMutation.isPending || retryMutation.isPending;
  return {
    row: shown,
    // 開いている依頼が今の一覧に無いか。送っている間は、成功して消えた形と見分けられないので無いとしない
    gone: row === undefined && shown !== undefined && !pending,
    confirming,
    confirmText: cancelText(shown?.state ?? ""),
    askCancel: () => {
      setFailure(null);
      setConfirming(true);
    },
    keep: () => {
      setConfirming(false);
    },
    cancel,
    retry,
    pending,
    failure,
  };
}
