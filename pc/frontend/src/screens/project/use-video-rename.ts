import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";
import { useRenameVideoMutation } from "../../queries/video";

const titleCode = "VIDEO_INVALID_TITLE";
// 送る前の検査（ui.md の「題は1文字以上」）に落ちたときに題の欄の下に出す文
export const titleRuleText = "題を入れてください。";

export type VideoRenameOptions = {
  // 題を変える動画。マップを読み直したら新しい版で渡し直す
  video: VideoResponse;
  // 変えた後に呼ぶ
  onClose: () => void;
};

// 動画の題を変えるモーダルの判断（ui.md の「動画のメニュー」の名前を変える）。欄の値、送る前の検査、誤りを欄の下と Banner に
// 分けること、フォーカスの行き先を持つ。開いたら題の欄へ移り、題の誤りは題の欄へ戻す。変えたら知らせて閉じる。
// 送るときの版は、そのときの video の版にする（版が違って断られた後は、読み直した新しい版で送り直せる）
export function useVideoRename({ video, onClose }: VideoRenameOptions) {
  const mutation = useRenameVideoMutation();
  const [title, setTitle] = useState(video.title);
  const [checked, setChecked] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const titleInput = useRef<HTMLInputElement | null>(null);

  // 題の欄に付ける ref。開いたときに題の欄へ移すのは、dialog の showModal に任せる（autofocus の欄へ移す）
  const titleRef = (element: HTMLInputElement | null) => {
    titleInput.current = element;
    element?.setAttribute("autofocus", "");
  };

  const empty = title.trim() === "";
  const code = errorCode(error);
  const savedText = error === null ? undefined : errorMessage(error);

  // 送る。form の既定の送信を止めるのは部品
  const submit = async () => {
    if (empty) {
      // 移った時点の欄に誤りの文が結ばれているよう、誤りを描いてから移す
      flushSync(() => {
        setChecked(true);
        setError(null);
      });
      titleInput.current?.focus();
      return;
    }
    setChecked(false);
    setError(null);
    try {
      await mutation.mutateAsync({ videoId: video.id, title, expectedRevision: video.revision });
      showToast({ message: `名前を「${title.trim()}」に変えました` });
      onClose();
    } catch (error_) {
      flushSync(() => {
        setError(error_);
      });
      if (errorCode(error_) === titleCode) {
        titleInput.current?.focus();
      }
    }
  };

  // 送る前の検査に落ちたときは、中核の答えより先に題の欄の下に出す
  const titleError = (): string | undefined => {
    if (checked && empty) {
      return titleRuleText;
    }
    return code === titleCode && savedText !== undefined ? `${savedText.title}${savedText.description}` : undefined;
  };

  return {
    title,
    changeTitle: setTitle,
    titleRef,
    titleError: titleError(),
    bannerText: code === titleCode ? null : (savedText ?? null),
    pending: mutation.isPending,
    submit,
  };
}
