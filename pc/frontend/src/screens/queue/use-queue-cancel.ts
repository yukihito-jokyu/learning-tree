import { useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useCancelRequestMutation } from "../../queries/request";

// 依頼の「依頼を取り消す」の判断（ui.md の「作成キュー」の「取り消すは「依頼を取り消す」（作成中・待ち・失敗のどれも確認の後）」と、
// 設計書の「依頼を取り消す」）。部品はこの答えを見せるだけ

export type QueueCancelOptions = {
  // 選んでいる依頼
  request: RequestResponse;
  // 確かめの題に出す依頼の題
  title: string;
  // 取り消せずに閉じたときの誤りを、依頼ごとに作り直されない作成キューの中身で持つもの（useQueueCancelNotice）
  notice: CancelNotice;
};

// 取り消せずに閉じたときの誤りの要素の id
export const cancelNoticeId = "queue-cancel-notice";

// 取り消せる状態（設計書の「waiting・running・failed・cancelingで許可する」）。取り消し中は止まるのを待つだけなので出さない
const cancelableStates = new Set(["waiting", "running", "failed"]);

// 取り消した後にフォーカスを移す先の id。取り消し中になった依頼は右の枠に残るのでその題へ、すぐ取り消し済みになった依頼は
// 一覧から消えて右の枠が別の依頼か空の画面に替わるので、いつもある画面の見出しへ移す。「依頼を取り消す」のボタンはどちらも無くなる
export const detailTitleId = "queue-detail-title";
export const screenTitleId = "queue-title";

// 状態が変わっていて取り消せなかったとき（ui.md の「STATE_CONFLICTは「状態が変わりました」と示して読み直す」）と、
// ほかの画面で先に取り消されて依頼が無かったときの文
const stateConflictText: ErrorText = {
  title: "状態が変わりました。",
  description: "作成キューを読み直しました。完了した依頼と取り消した依頼は取り消せません。",
};

// 確かめの本文。作成中は、作りかけの場面が消えることを先に伝える（設計書の「作りかけの場面が消え、元に戻せない」）
export function cancelText(state: string): string {
  return state === "running" ? "作りかけの場面は消えます。元に戻せません。" : "キューから外します。元に戻せません。";
}

// 取り消した後の知らせ。取り消し中は、止まってから取り消し済みになることを伝える
export function canceledToast(state: string, title: string): string {
  return state === "canceling"
    ? `「${title}」の取り消しを始めました。作成が止まると取り消し済みになります`
    : `「${title}」の依頼を取り消しました`;
}

// id の要素へフォーカスを移す
function focusById(id: string) {
  document.querySelector<HTMLElement>(`#${id}`)?.focus();
}

// 断られたときだけ出る要素の ref に渡し、確かめの中の最初のボタン（やめる）へフォーカスを移す。
// 押した「取り消す」は送っている間に押せなくなり、フォーカスが外れるため。フックの外に置いて同じ関数のままにする
const focusFirstButton = (node: HTMLDivElement | null) => {
  node?.closest("dialog")?.querySelector("button")?.focus();
};

// 取り消せずに閉じたときの誤り。依頼ごとに作り直す QueueCancel ではなく、作成キューの中身（QueueContent）で持つ。
// 断られた時には一覧の読み直しが済んでいて、選んでいた依頼が完了で並びの下へ移るか一覧から消え、右の枠が別の依頼に
// 替わって QueueCancel が作り直されるため。もう一度試せなかったとき（use-queue-retry.ts）も同じ置き場に出す。消えるのは、行を選んだとき・絞り込みを変えたとき（useQueue が clear を呼ぶ）、
// 次に確かめを開いたとき、「閉じる」を押したとき（ui.md の「作成キュー」の保存結果）と、「もう一度試す」を押したとき。
// 「閉じる」で消したら、押したボタンが無くなるので、いつもある画面の見出しへフォーカスを移す（rules 10.10。描いてから移す）
export function useQueueCancelNotice() {
  const [notice, setNotice] = useState<ErrorText | null>(null);
  return {
    notice,
    show: setNotice,
    clear: () => {
      setNotice(null);
    },
    dismiss: () => {
      flushSync(() => {
        setNotice(null);
      });
      focusById(screenTitleId);
    },
  };
}

export type CancelNotice = ReturnType<typeof useQueueCancelNotice>;

// 「依頼を取り消す」で確かめを開き、「取り消す」で中核を呼ぶ。開いたときは「やめる」へフォーカスが移る（Dialog）。
// 確かめは外側を押しても閉じない（Dialog は scrim の上の押下で閉じない）。Esc と「やめる」で閉じる。
// 取り消せたら閉じて知らせ、フォーカスを右の枠の題か画面の見出しへ移す。状態が変わっていたか依頼が無かったら、閉じて作成キューの中身に
// 誤りを残し（notice）、その文へフォーカスを移す。右の枠が別の依頼に替わってこの部品が作り直されていても同じにする。ほかの失敗は閉じずに Banner で出し、「やめる」へフォーカスを移す（focusFirstButton）。
// 閉じるのは flushSync で描いてから行い、dialog の close がフォーカスを戻した後で移す（rules 10.10）
export function useQueueCancel({ request, title, notice }: QueueCancelOptions) {
  const mutation = useCancelRequestMutation();
  const [open, setOpen] = useState(false);
  const [pending, setPending] = useState(false);
  // 確かめの中の Banner に出す誤り
  const [error, setError] = useState<ErrorText | null>(null);

  const confirm = async () => {
    if (pending) {
      return;
    }
    setError(null);
    setPending(true);
    try {
      const res = await mutation.mutateAsync({ requestId: request.id });
      const state = res?.state ?? "canceled";
      showToast({ message: canceledToast(state, title) });
      flushSync(() => {
        setPending(false);
        setOpen(false);
      });
      focusById(state === "canceling" ? detailTitleId : screenTitleId);
    } catch (error_) {
      const code = errorCode(error_);
      if (code === "STATE_CONFLICT" || code === "REQUEST_NOT_FOUND") {
        flushSync(() => {
          setPending(false);
          setOpen(false);
          notice.show(stateConflictText);
        });
        focusById(cancelNoticeId);
        return;
      }
      flushSync(() => {
        setPending(false);
        setError(errorMessage(error_));
      });
    }
  };

  return {
    cancelable: cancelableStates.has(request.state),
    open: () => {
      setError(null);
      notice.clear();
      setOpen(true);
    },
    dialogOpen: open,
    close: () => {
      if (!pending) {
        setOpen(false);
      }
    },
    confirm,
    pending,
    title: `「${title}」の依頼を取り消しますか`,
    body: cancelText(request.state),
    error,
    focusFirstButton,
  };
}
