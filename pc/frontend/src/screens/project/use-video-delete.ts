import { useQuery } from "@tanstack/react-query";
import { showToast } from "@learning-tree/ui/components/toast";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorCurrentState, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useDeleteVideoMutation, videoDeletePreviewQueryOptions } from "../../queries/video";
import type { RestoreTarget } from "./use-video-restore";

// 削除を断られたとき（STATE_CONFLICT）の文（ui.md の「動画のメニュー」の保存結果）。中核は完了（ready）の動画だけを消し、
// 作成中（making。作成の依頼が失敗したものを含む）の動画は依頼の取り消しで消す（interfaces.md の「動画を削除する」）。
// そのため、断られた理由を、中核が返す今の状態と、作成に失敗したかで3つに分ける。文は人が決めた（2026-12-12、#312 の質問で答えた）
const blockedMessages = {
  // 作成に失敗した動画。作成キューで失敗した依頼を取り消すと、動画の行とフォルダも消える（遷移「failed → canceled」）
  failed: {
    title: "作成に失敗した動画は削除できません。",
    description: "作成キューでこの動画の依頼を取り消すと、動画も消えます。",
  },
  // 作成の依頼が待ちか作成中の動画
  making: {
    title: "作成中の動画は削除できません。",
    description: "作成キューでこの動画の依頼を取り消すと、動画も消えます。",
  },
  // 完了の動画で、動画か派生に待ち・作成中・取り消し中の依頼がある
  activeRequest: {
    title: "この動画か派生に、待ち・作成中・取り消し中の依頼があるため削除できません。",
    description: "先に依頼を取り消してください。",
  },
} satisfies Record<string, ErrorText>;

// blockedMessage は、断られたときの文を、中核が返す今の状態（無ければ帯の状態）と、帯の「失敗」から選ぶ
function blockedMessage(failure: unknown, video: VideoResponse): ErrorText {
  if ((errorCurrentState(failure) ?? video.state) !== "making") {
    return blockedMessages.activeRequest;
  }
  return video.failed ? blockedMessages.failed : blockedMessages.making;
}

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

// 断られた以外の誤り（保存の失敗など）の文の ref に渡し、その文へフォーカスを移す（#196 の「誤りの文へフォーカスを移す」にそろえる）。
// 送っている間は「削除する」を押せなくなりフォーカスが外れるので、読み上げで誤りが分かるように文で受ける。人が決めた（2026-12-07、PR #208）
const focusError = (node: HTMLDivElement | null) => {
  node?.focus();
};

// 動画の削除の確かめの判断（ui.md の「動画のメニュー」の削除）。開くと一緒に消える派生の本数を数え、「削除する」で動画と派生を削除し、
// 消せたら「元に戻す」を付けて知らせ（押すと onRestore を呼ぶ）、onDeleted を呼ぶ。数えるときも消すときも、依頼があって断られたら、もう一度押しても同じなので「削除する」を押せなくし、
// フォーカスを「やめる」へ移す。ほかの失敗は閉じずに Banner で出し、フォーカスを Banner へ移す
export function useVideoDelete(
  video: VideoResponse,
  onDeleted: () => void,
  onRestore: (target: RestoreTarget) => void,
) {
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
        onSuccess: (res) => {
          const message = `「${video.title}」を削除しました`;
          // 答えが空なら戻すまとまりが分からないので、「元に戻す」を付けない（一覧の「削除した動画」からは戻せる）
          showToast(
            res === null
              ? { message }
              : {
                  message,
                  action: {
                    label: "元に戻す",
                    onClick: () => {
                      onRestore({ deleteGroupId: res.deleteGroupId, title: video.title });
                    },
                  },
                },
          );
          onDeleted();
        },
      },
    );
  };

  const banner = () => {
    if (failure === null) {
      return null;
    }
    return blocked ? blockedMessage(failure, video) : errorMessage(failure);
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
    // 断られた以外の誤りのときに Banner の ref に渡す（受ける要素は tabIndex={-1} にする）
    focusError,
    confirm,
    pending: mutation.isPending,
    confirmDisabled: preview.data === undefined || previewError !== null || blocked,
  };
}
