import { useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { requestListQueryOptions, useUpdateRequestMutation } from "../../queries/request";

// 待ちの依頼の「指示文を直す」の判断（ui.md の「作成キュー」の「指示文を直す」と入力検査「指示文の直しは1文字以上」）。
// 部品はこの答えを見せるだけ

export type QueueInstructionEditOptions = {
  // 選んでいる依頼。待ちの間だけ直せる
  request: RequestResponse;
};

// 開いている間の欄。revision と original は開いたとき（REVISION_CONFLICT の後は読み直したとき）の依頼の版と指示文
type Draft = { revision: number; original: string; text: string };

// 指示文の欄の下に出す文。送る前の確かめと、中核の REQUEST_INVALID_INSTRUCTION で同じ文にする
export const instructionRuleText = "前後の空白を除いて、1文字以上4000文字以下で入れてください。";

// 待ちでなくなって直せなかったときの文（ui.md の「STATE_CONFLICTは「状態が変わりました」と示して読み直す」）
const stateConflictText: ErrorText = {
  title: "状態が変わりました。",
  description: "作成キューを読み直しました。指示文を直せるのは待ちの依頼だけです。",
};

// 送るのは開いたときの版にする。開いている間に別の画面で変わったら REVISION_CONFLICT になり、
// 読み直した指示文が開いたときと違えば欄をその文に替え（別の画面で直された）、同じなら書いた文を残して版だけ進める。
// 処理役が先に取り出した（STATE_CONFLICT）ときは、もう直せないので閉じ、誤りを右の枠に残して、その文へフォーカスを移す
// （押したボタンが消え、閉じた後のフォーカスが body に落ちるため）
export function useQueueInstructionEdit({ request }: QueueInstructionEditOptions) {
  const queryClient = useQueryClient();
  const mutation = useUpdateRequestMutation();
  const [draft, setDraft] = useState<Draft | null>(null);
  // 欄の誤り（送る前の確かめか、中核の REQUEST_INVALID_INSTRUCTION）
  const [fieldError, setFieldError] = useState<string | undefined>();
  // モーダルの中の Banner に出す誤り
  const [error, setError] = useState<unknown>(null);
  // 閉じた後に右の枠に残す誤り
  const [closedError, setClosedError] = useState<ErrorText | null>(null);
  const textInput = useRef<HTMLTextAreaElement | null>(null);
  const banner = useRef<HTMLDivElement | null>(null);
  const editable = request.state === "waiting" && request.instruction !== null;

  // 指示文の欄に付ける ref。開いたときに欄へ移すのは、dialog の showModal に任せる（autofocus の欄へ移す）
  const textRef = (element: HTMLTextAreaElement | null) => {
    textInput.current = element;
    if (element !== null) {
      element.setAttribute("autofocus", "");
    }
  };

  const open = () => {
    if (!editable || request.instruction === null) {
      return;
    }
    setDraft({ revision: request.revision, original: request.instruction, text: request.instruction });
    setFieldError(undefined);
    setError(null);
    setClosedError(null);
  };

  const close = () => {
    if (mutation.isPending) {
      return;
    }
    setDraft(null);
  };

  // 誤りを描いてから欄へ移す（移った時点の欄に誤りの文が結ばれているように）
  const showFieldError = (text: string) => {
    flushSync(() => {
      setFieldError(text);
      setError(null);
    });
    textInput.current?.focus();
  };

  // REVISION_CONFLICT の後に、読み直した一覧から今の依頼を取って、欄の版と（別の画面で直されていれば）文を替える
  const reloadDraft = (current: Draft) => {
    const latest = queryClient.getQueryData(requestListQueryOptions().queryKey)?.find((r) => r.id === request.id);
    if (latest === undefined || latest.instruction === null) {
      return current;
    }
    const changed = latest.instruction !== current.original;
    return {
      revision: latest.revision,
      original: latest.instruction,
      text: changed ? latest.instruction : current.text,
    };
  };

  const submit = async () => {
    if (draft === null || mutation.isPending) {
      return;
    }
    if (draft.text.trim() === "") {
      showFieldError(instructionRuleText);
      return;
    }
    setFieldError(undefined);
    setError(null);
    try {
      await mutation.mutateAsync({ requestId: request.id, expectedRevision: draft.revision, instruction: draft.text });
      // 文はデザインの「指示文を直しました」
      showToast({ message: "指示文を直しました" });
      setDraft(null);
    } catch (error_) {
      const code = errorCode(error_);
      if (code === "REQUEST_INVALID_INSTRUCTION") {
        showFieldError(instructionRuleText);
        return;
      }
      if (code === "STATE_CONFLICT") {
        flushSync(() => {
          setDraft(null);
          setClosedError(stateConflictText);
        });
        banner.current?.focus();
        return;
      }
      // 送るボタンが残るので、フォーカスは動かさない。誤りの文は Banner の alert で読まれる
      setError(error_);
      if (code === "REVISION_CONFLICT") {
        setDraft(reloadDraft(draft));
      }
    }
  };

  return {
    editable,
    open,
    dialogOpen: draft !== null,
    text: draft?.text ?? "",
    changeText: (text: string) => {
      setDraft((prev) => (prev === null ? prev : { ...prev, text }));
    },
    textRef,
    fieldError,
    error: error === null ? null : errorMessage(error),
    submit,
    close,
    pending: mutation.isPending,
    closedError,
    bannerRef: banner,
  };
}
