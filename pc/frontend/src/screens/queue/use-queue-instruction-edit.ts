import { useQueryClient } from "@tanstack/react-query";
import { useId, useRef, useState } from "react";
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

// 開いている間の欄。revision と base は、開いたとき（REVISION_CONFLICT の後は読み直したとき）の依頼の版と指示文。
// 送るのは revision で、base は REVISION_CONFLICT のときにほかの画面で指示文が直されたかを比べるのに使う
type Draft = { revision: number; base: string; text: string };

// 中核の REQUEST_INVALID_INSTRUCTION（4000文字を超えた）のときに、指示文の欄の下に出す文
export const instructionRuleText = "前後の空白を除いて、1文字以上4000文字以下で入れてください。";

// 欄が空で「保存する」を押せない理由（デザインの Queue.dc.html は空のとき押せなくする）
export const emptyNoteText = "指示文を入れると保存できます";

// 待ちでなくなって直せなかったときの文（ui.md の「STATE_CONFLICTは「状態が変わりました」と示して読み直す」）
const stateConflictText: ErrorText = {
  title: "状態が変わりました。",
  description: "作成キューを読み直しました。指示文を直せるのは待ちの依頼だけです。",
};

// ほかの画面で指示文が直されていたときの文（ui.md の「REVISION_CONFLICTは「別の画面で変わりました」と示して読み直す」に、
// 何が変わったかを足したもの）。読み直した文は Banner の下に見せ、欄の書いた文は消さない
const instructionChangedText: ErrorText = {
  title: "別の画面で指示文が直されました。",
  description: "読み直した指示文を下に出しました。書いた文は欄に残しています。このまま保存すると、書いた文で直します。",
};

// 誤りの後のフォーカスの行き先
type FocusTarget = "field" | "save" | "closedBanner";

// 送るのは開いたときの版にする。開いている間に別の画面で変わったら REVISION_CONFLICT になり、読み直した版へ進める。
// 指示文も直されていたら、欄の書いた文は残したまま、読み直した文を見せる（もう一度保存すれば書いた文で直る）。
// 処理役が先に取り出した（STATE_CONFLICT）ときは、もう直せないので閉じ、誤りを右の枠に残して、その文へフォーカスを移す。
// 保存の間は「保存する」が押せなくなりフォーカスが外れるので、送っている間はこのフックの状態で持ち、終わったら
// flushSync で押せるように描いてから、誤りに合う所（欄・保存する・右の枠の誤り）へ移す（rules 10.10）
export function useQueueInstructionEdit({ request }: QueueInstructionEditOptions) {
  const queryClient = useQueryClient();
  const mutation = useUpdateRequestMutation();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [saving, setSaving] = useState(false);
  // 欄の誤り（中核の REQUEST_INVALID_INSTRUCTION）
  const [fieldError, setFieldError] = useState<string | undefined>();
  // モーダルの中の Banner に出す誤り
  const [error, setError] = useState<ErrorText | null>(null);
  // ほかの画面で直されていた指示文。無ければ null
  const [reloaded, setReloaded] = useState<string | null>(null);
  // 閉じた後に右の枠に残す誤り
  const [closedError, setClosedError] = useState<ErrorText | null>(null);
  const textInput = useRef<HTMLTextAreaElement | null>(null);
  const saveButton = useRef<HTMLButtonElement | null>(null);
  const banner = useRef<HTMLDivElement | null>(null);
  const emptyNoteId = useId();
  const editable = request.state === "waiting" && request.instruction !== null;
  const empty = draft === null || draft.text.trim() === "";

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
    setDraft({ revision: request.revision, base: request.instruction, text: request.instruction });
    setFieldError(undefined);
    setError(null);
    setReloaded(null);
    setClosedError(null);
  };

  const close = () => {
    if (saving) {
      return;
    }
    setDraft(null);
  };

  const focusTargets = { field: textInput, save: saveButton, closedBanner: banner };

  // 読み直した一覧から、今の依頼を取る
  const findLatest = () =>
    queryClient.getQueryData(requestListQueryOptions().queryKey)?.find((r) => r.id === request.id);

  // 失敗の答えを、欄の誤り・Banner・閉じて右の枠に残す、に分けて描き、フォーカスの行き先を返す
  const applyError = (error_: unknown, current: Draft): FocusTarget => {
    const code = errorCode(error_);
    if (code === "REQUEST_INVALID_INSTRUCTION") {
      setFieldError(instructionRuleText);
      return "field";
    }
    if (code === "STATE_CONFLICT") {
      setDraft(null);
      setClosedError(stateConflictText);
      return "closedBanner";
    }
    if (code === "REVISION_CONFLICT") {
      const latest = findLatest();
      if (latest !== undefined && latest.instruction !== null) {
        setDraft({ ...current, revision: latest.revision, base: latest.instruction });
        if (latest.instruction !== current.base) {
          setError(instructionChangedText);
          setReloaded(latest.instruction);
          return "save";
        }
      }
    }
    setError(errorMessage(error_));
    return "save";
  };

  const submit = async () => {
    if (draft === null || saving || empty) {
      return;
    }
    setFieldError(undefined);
    setError(null);
    setReloaded(null);
    setSaving(true);
    let target: FocusTarget | null = null;
    try {
      await mutation.mutateAsync({ requestId: request.id, expectedRevision: draft.revision, instruction: draft.text });
      // 文はデザインの「指示文を直しました」
      showToast({ message: "指示文を直しました" });
    } catch (error_) {
      target = applyError(error_, draft);
    }
    flushSync(() => {
      setSaving(false);
      if (target === null) {
        // 閉じると、dialog の close が開く前の場所（「指示文を直す」）へフォーカスを戻す
        setDraft(null);
      }
    });
    if (target !== null) {
      focusTargets[target].current?.focus();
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
    error,
    reloaded,
    // 欄が空のときは「保存する」を押せなくし、理由の文（emptyNoteId）に結ぶ
    empty,
    emptyNoteId,
    saveButtonRef: saveButton,
    submit,
    close,
    saving,
    closedError,
    bannerRef: banner,
  };
}
