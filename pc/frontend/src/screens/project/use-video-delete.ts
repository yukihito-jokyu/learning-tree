import { useQuery } from "@tanstack/react-query";
import { showToast } from "@learning-tree/ui/components/toast";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useDeleteVideoMutation, videoDeletePreviewQueryOptions } from "../../queries/video";

// 動画か子孫に待ち・作成中・取り消し中の依頼があって断られたとき（STATE_CONFLICT）の文（ui.md の「動画のメニュー」の
// 「STATE_CONFLICTの削除は「先に依頼を取り消してください」と示す」）。作成中の動画を消そうとしたときも同じ
export const activeRequestMessage: ErrorText = {
  title: "作成中か、待ち・作成中の依頼がある動画は削除できません。",
  description: "先に依頼を取り消してください。",
};

// 削除の確かめの文（ui.md の「削除の確認は「派生n本も一緒に消えます。30日の間は元に戻せます。」とする」）。派生が無ければ本数の文を出さない
export function deleteText(descendantCount: number): string {
  const restore = "30日の間は元に戻せます。";
  return descendantCount > 0 ? `派生${descendantCount}本も一緒に消えます。${restore}` : restore;
}

// 断られたときだけ出る要素の ref に渡し、確かめの中の最初のボタン（やめる）へフォーカスを移す。
// 押した「削除する」が押せなくなるとフォーカスが外れるため。フックの外に置いて同じ関数のままにし、描き直すたびにフォーカスを奪わない
const focusFirstButton = (node: HTMLDivElement | null) => {
  node?.closest("dialog")?.querySelector("button")?.focus();
};

// 動画の削除の確かめの判断（ui.md の「動画のメニュー」の削除）。開くと一緒に消える派生の本数を数え、「削除する」で動画と派生を削除し、
// 消せたら知らせて onDeleted を呼ぶ。数えるときも消すときも、依頼があって断られたら、もう一度押しても同じなので「削除する」を押せなくし、
// フォーカスを「やめる」へ移す。ほかの失敗は閉じずに Banner で出す
export function useVideoDelete(video: VideoResponse, onDeleted: () => void) {
  const preview = useQuery(videoDeletePreviewQueryOptions(video.id));
  const mutation = useDeleteVideoMutation();

  // 消し始めた後は、map_changed で数え直した答え（もう無い）を誤りとして出さない
  const previewError = mutation.isIdle ? preview.error : null;
  const failure = mutation.error ?? previewError;
  const blocked = errorCode(failure) === "STATE_CONFLICT";

  const confirm = () => {
    mutation.mutate(
      { videoId: video.id },
      {
        onSuccess: () => {
          showToast({ message: `「${video.title}」を削除しました` });
          onDeleted();
        },
      },
    );
  };

  const banner = () => {
    if (failure === null) {
      return null;
    }
    return blocked ? activeRequestMessage : errorMessage(failure);
  };

  return {
    // 一緒に消える本数を数えている間
    counting: preview.isPending,
    // 一緒に消える派生の本数。数えている間と、数えられなかったときは undefined
    descendantCount: previewError === null ? preview.data?.descendantCount : undefined,
    // Banner に出す誤り。無ければ null
    bannerText: banner(),
    blocked,
    // 断られたときに Banner の ref に渡す
    focusFirstButton,
    confirm,
    pending: mutation.isPending,
    confirmDisabled: preview.data === undefined || previewError !== null || blocked,
  };
}
