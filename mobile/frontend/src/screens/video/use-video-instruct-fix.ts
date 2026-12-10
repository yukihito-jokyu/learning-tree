import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorCode } from "../../error-messages";
import { useCreateRequestMutation } from "../../queries/request";
import { newClientRequestId } from "../request/request-fields";
import { updateVideoFixDraft, useVideoFixDraft } from "./video-fix-draft";
import type { PendingInstruct } from "./video-fix-draft";
import { instructAnswered } from "./video-fix-errors";

// 直したいことが空のまま頼んだときに、欄の下に出す文（ui.md の「手直し（PCアプリ）」の「指示は1文字以上」。PC の画面と同じ文）
export const instructionEmptyText = "直したいことを入れてください。";
// 場面の欄で直した文を保存していない間に、「頼む」の下に出す文（PC の画面と同じ文。人が決めた（2026-12-08、PR #227 の質問で答えた））
export const unsavedFixText = "直した文を保存してから頼んでください。";

// 指示での手直しの create_request の中身（kind に関係しない項目は空にする。agent は送らず PC の設定の既定にする）
function instructFixBody(projectId: string, videoId: string, instruction: string, clientRequestId: string) {
  return {
    clientRequestId,
    kind: "instruct_fix",
    projectId,
    templateId: "",
    title: "",
    description: "",
    parentVideoId: "",
    cutTimeMs: 0,
    term: "",
    videoId,
    instruction,
    agent: null,
  };
}

// 送りかけの client_request_id を使い続け（無ければ作り）、送る直したいことを覚える
function nextPending(pending: PendingInstruct | null, instruction: string): PendingInstruct {
  const current = pending ?? { clientRequestId: newClientRequestId(), instructions: [] };
  return current.instructions.includes(instruction)
    ? current
    : { ...current, instructions: [...current.instructions, instruction] };
}

// PC が前の依頼を返し（duplicate）、その値で送った直したいことに今のものと違うものがあるか
function otherWasCreated(duplicate: boolean, sent: PendingInstruct, instruction: string): boolean {
  return duplicate && sent.instructions.some((other) => other !== instruction);
}

export type InstructFixOptions = {
  projectId: string;
  video: { id: string; title: string };
  // 場面の欄で直した文を保存していないか。している間は頼めない
  unsaved: boolean;
  // 頼み始めたとき（前の帯を消す）と、断られたとき（画面の上の帯に出す）に呼ぶ
  onStart: () => void;
  onFailed: (error: unknown) => void;
  openQueue: () => void;
  onRequested: () => void;
};

// 直したいことを書いて頼む判断（ui.md の「スマホアプリ 手直し」。モデルの選択は置かず、依頼の AI とモデルは PC の設定の既定にする）。
// 空なら送らずに欄の下に誤りを出して欄へ移る。直したいことの形の誤り（REQUEST_INVALID_INSTRUCTION）も欄の下に出し、ほかは画面の上の帯に
// 出す（既定のモデルが使えないときに画面の上の誤りの文へ移るのは、人が決めた（2026-12-07、PR #196））。直したいことと送りかけの
// client_request_id は画面の外に持ち、答えが来るまで同じ値で送り直す。頼むと「キューを見る」付きで知らせて動画の画面へ戻る
export function useVideoInstructFix({
  projectId,
  video,
  unsaved,
  onStart,
  onFailed,
  openQueue,
  onRequested,
}: InstructFixOptions) {
  const { requesting, instruction } = useVideoFixDraft(video.id);
  const mutation = useCreateRequestMutation();
  // 空のまま頼もうとしたか。した後は、直すたびに欄の下の文を直す
  const [checked, setChecked] = useState(false);
  const [fieldError, setFieldError] = useState<string>();
  const instructionElement = useRef<HTMLTextAreaElement | null>(null);
  const empty = instruction.trim() === "";

  const keepRequesting = (pending: PendingInstruct | null) => {
    updateVideoFixDraft(video.id, (current) => ({ ...current, requesting: pending }));
  };

  // 直したいことの形の誤りは欄の下に出して欄へ移り、ほかは画面の上の帯に出す
  const failed = (error: unknown) => {
    if (errorCode(error) !== "REQUEST_INVALID_INSTRUCTION") {
      onFailed(error);
      return;
    }
    flushSync(() => {
      setFieldError("前後の空白を除いて、1文字以上4000文字以下で入れてください。");
    });
    instructionElement.current?.focus();
  };

  const changeInstruction = (value: string) => {
    setFieldError(undefined);
    updateVideoFixDraft(video.id, (current) => ({ ...current, instruction: value }));
  };

  const request = async () => {
    if (unsaved) {
      return;
    }
    if (empty) {
      flushSync(() => {
        setChecked(true);
        setFieldError(undefined);
      });
      instructionElement.current?.focus();
      return;
    }
    onStart();
    setFieldError(undefined);
    const sending = nextPending(requesting, instruction);
    keepRequesting(sending);
    let created;
    try {
      created = await mutation.mutateAsync(instructFixBody(projectId, video.id, instruction, sending.clientRequestId));
    } catch (error) {
      keepRequesting(instructAnswered(error) ? null : sending);
      failed(error);
      return;
    }
    keepRequesting(null);
    // 送れたか分からなかった前の依頼が入っていて、今の直したいことがそれと違うなら、今の直したいことは残して画面に残る
    if (otherWasCreated(created?.duplicate === true, sending, instruction)) {
      showToast({
        message: `前に送った「${video.title}」の手直しが入っていました。今の直したいことはまだ送っていません`,
        action: { label: "キューを見る", onClick: openQueue },
      });
      return;
    }
    changeInstruction("");
    showToast({
      message: `「${video.title}」の手直しを作成キューに入れました`,
      action: { label: "キューを見る", onClick: openQueue },
    });
    onRequested();
  };

  return {
    instruction,
    changeInstruction,
    instructionRef: (element: HTMLTextAreaElement | null) => {
      instructionElement.current = element;
    },
    instructionError: checked && empty ? instructionEmptyText : fieldError,
    // 頼めない理由（保存していない直しがあるとき）。null なら頼める
    blockedText: unsaved ? unsavedFixText : null,
    requesting: mutation.isPending,
    request,
  };
}
