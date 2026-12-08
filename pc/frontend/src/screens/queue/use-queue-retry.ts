import { useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useRetryRequestMutation } from "../../queries/request";
import type { QueueFilter } from "./use-queue";
import type { CancelNotice } from "./use-queue-cancel";
import { cancelNoticeId, detailTitleId, screenTitleId } from "./use-queue-cancel";

// 失敗した依頼の「もう一度試す」の判断（ui.md の「作成キュー」の「もう一度試すは「失敗した依頼をもう一度試す」」と、
// 設計書の「失敗した依頼をもう一度試す」）。部品はこの答えを見せるだけ

export type QueueRetryOptions = {
  // 選んでいる依頼
  request: RequestResponse;
  // 知らせに出す依頼の題
  title: string;
  // 試せなかったときの誤りの置き場（作成キューの中身が持つ、取り消しと同じもの）
  notice: CancelNotice;
  // 今の絞り込み。試した後のフォーカスの行き先を決める
  filter: QueueFilter;
};

// 状態が変わっていて試せなかったとき（ui.md の「STATE_CONFLICTは「状態が変わりました」と示して読み直す」）と、
// ほかの画面で先に取り消されて依頼が無かったときの文
const stateConflictText: ErrorText = {
  title: "状態が変わりました。",
  description: "作成キューを読み直しました。もう一度試せるのは、失敗した依頼だけです。",
};

// 一覧が古いことを表す答え。どれも「状態が変わりました」と示す
const staleCodes = new Set(["STATE_CONFLICT", "REVISION_CONFLICT", "REQUEST_NOT_FOUND"]);

// 派生の作成でない依頼（元の動画の作成・書き出し）の対象の動画が削除されていて試せなかったとき（PARENT_DELETED）の文。
// 共通の PARENT_DELETED の文は切り出し元を名指すので、切り出し元の無い依頼にはこの文を出す。30日後の掃除で動画が消えていると
// 元に戻せないが、画面は依頼の動画を持たず見分けられないので、元に戻す出口と取り消す出口の両方を書く
const videoDeletedText: ErrorText = {
  title: "動画が削除されています。",
  description:
    "30日以内なら、削除した動画を元に戻してからもう一度お試しください。戻せないときは、この依頼を取り消してください。",
};

// 試せなかったときに出す文。一覧が古ければ「状態が変わりました」、派生の作成でない依頼の PARENT_DELETED なら videoDeletedText、
// ほかはその誤りの文
function retryErrorText(error: unknown, kind: string): ErrorText {
  const code = errorCode(error);
  if (code !== undefined && staleCodes.has(code)) {
    return stateConflictText;
  }
  if (code === "PARENT_DELETED" && kind !== "derive_create") {
    return videoDeletedText;
  }
  return errorMessage(error);
}

// もう一度試した後の知らせ（デザインの Queue.dc.html の文）
export function retriedToast(title: string): string {
  return `「${title}」をもう一度キューに入れました`;
}

// 試した後のフォーカスの行き先の id。押したボタンは依頼が待ちになって無くなる。待ちの依頼が見える絞り込みでは、
// 同じ依頼が右の枠に残るのでその題へ移す。絞り込みが「失敗」なら依頼が一覧から消え、右の枠が別の依頼か空の画面に替わるので、
// いつもある画面の見出しへ移す。一覧の読み直しが描かれるのは答えの後なので、描かれた後の画面からではなく絞り込みから決める
export function retryFocusId(filter: QueueFilter): string {
  return filter === "failed" ? screenTitleId : detailTitleId;
}

// 「もう一度試す」で中核を呼ぶ。確かめは出さない（待ちに戻すだけで、元に戻せない操作ではない）。
// 試せたら知らせ、フォーカスを右の枠の題か画面の見出しへ移す（retryFocusId）。試せなかったら retryErrorText の文を、
// 作成キューの中身のいちばん上（取り消しが断られたときと同じ置き場）に出し、その文へフォーカスを移す。押したときに前の誤りは消す。
// 送っている間はボタンを押せなくする。送っている間にほかの失敗した依頼を選んでも同じにし、答えが来るまで次を送らない。
// フォーカスは flushSync で描いてから移す（rules 10.10）
export function useQueueRetry({ request, title, notice, filter }: QueueRetryOptions) {
  const mutation = useRetryRequestMutation();
  const [pending, setPending] = useState(false);

  const retry = async () => {
    if (pending) {
      return;
    }
    notice.clear();
    setPending(true);
    try {
      await mutation.mutateAsync({ requestId: request.id });
      showToast({ message: retriedToast(title) });
      flushSync(() => {
        setPending(false);
      });
      document.querySelector<HTMLElement>(`#${retryFocusId(filter)}`)?.focus();
    } catch (error_) {
      flushSync(() => {
        setPending(false);
        notice.show(retryErrorText(error_, request.kind));
      });
      document.querySelector<HTMLElement>(`#${cancelNoticeId}`)?.focus();
    }
  };

  return {
    retryable: request.state === "failed",
    retry: () => {
      void retry();
    },
    pending,
  };
}
