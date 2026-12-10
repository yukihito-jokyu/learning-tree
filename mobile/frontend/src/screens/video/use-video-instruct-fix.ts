import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorCode } from "../../error-messages";
import { useCreateRequestMutation } from "../../queries/request";
import { newClientRequestId } from "../request/request-fields";
import { updateVideoFixDraft, useVideoFixDraft } from "./video-fix-draft";
import { fixAnswered } from "./video-fix-errors";

// 直したいことが空のまま頼んだときに、欄の下に出す文（ui.md の「手直し（PCアプリ）」の「指示は1文字以上」。PC の画面と同じ文）
export const instructionEmptyText = "直したいことを入れてください。";
// 場面の欄で直した文を保存していない間に、「頼む」の下に出す文（PC の画面と同じ文。人が決めた（2026-12-08、PR #227 の質問で答えた））
export const unsavedFixText = "直した文を保存してから頼んでください。";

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
    const clientRequestId = requesting ?? newClientRequestId();
    updateVideoFixDraft(video.id, (current) => ({ ...current, requesting: clientRequestId }));
    try {
      await mutation.mutateAsync({
        clientRequestId,
        kind: "instruct_fix",
        projectId,
        templateId: "",
        title: "",
        description: "",
        parentVideoId: "",
        cutTimeMs: 0,
        term: "",
        videoId: video.id,
        instruction,
        agent: null,
      });
    } catch (error) {
      if (fixAnswered(error)) {
        updateVideoFixDraft(video.id, (current) => ({ ...current, requesting: null }));
      }
      if (errorCode(error) === "REQUEST_INVALID_INSTRUCTION") {
        flushSync(() => {
          setFieldError("前後の空白を除いて、1文字以上4000文字以下で入れてください。");
        });
        instructionElement.current?.focus();
        return;
      }
      onFailed(error);
      return;
    }
    updateVideoFixDraft(video.id, (current) => ({ ...current, requesting: null, instruction: "" }));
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
