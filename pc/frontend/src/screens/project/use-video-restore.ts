import { useRef } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useRestoreVideoMutation } from "../../queries/video";

// 元に戻す削除のまとまりと、知らせに出す題（削除した動画の題）
export type RestoreTarget = {
  deleteGroupId: string;
  title: string;
};

// まとまりがもう無いとき（VIDEO_NOT_FOUND）の文。中核は戻すとまとまりの ID を空にするので、もう一度送るとこれになる。
// 題を変えるときの「動画が見つかりませんでした。」の説明（閉じて、マップを確かめる）は合わないので、元に戻すときの文にする
export const missingGroupMessage: ErrorText = {
  title: "元に戻す動画が見つかりませんでした。",
  description: "もう元に戻したか、30日を過ぎて消えたかもしれません。マップを確かめてください。",
};

// 誤りの文の ref に渡し、その文へフォーカスを移す（#196 の「誤りの文へフォーカスを移す」にそろえる）。
// フックの外に置いて同じ関数のままにし、描き直すたびにフォーカスを奪わない
const focusError = (node: HTMLDivElement | null) => {
  node?.focus();
};

// 削除した動画を元に戻す判断（ui.md の「ツリー」の「削除した動画」と、「動画のメニュー」の削除の後の知らせの「元に戻す」）。
// 戻せたら知らせる。一覧の「元に戻す」から戻したときは、押した行が一覧から消えるので、フォーカスを「削除した動画」の見出しへ移す。
// 失敗は知らせで済ませず、「削除した動画」の Banner に出してフォーカスを移す（知らせから戻したときも同じ所に出す）
export function useVideoRestore() {
  const mutation = useRestoreVideoMutation();
  const headingRef = useRef<HTMLHeadingElement>(null);

  const restore = (target: RestoreTarget, onRestored?: () => void) => {
    mutation.mutate(
      { deleteGroupId: target.deleteGroupId },
      {
        onSuccess: () => {
          showToast({ message: `「${target.title}」を元に戻しました` });
          onRestored?.();
        },
      },
    );
  };

  const banner = (): ErrorText | null => {
    if (mutation.error === null) {
      return null;
    }
    return errorCode(mutation.error) === "VIDEO_NOT_FOUND" ? missingGroupMessage : errorMessage(mutation.error);
  };

  return {
    // 削除の後の知らせの「元に戻す」から呼ぶ
    restore: (target: RestoreTarget) => {
      restore(target);
    },
    // 「削除した動画」の一覧の「元に戻す」から呼ぶ
    restoreFromList: (target: RestoreTarget) => {
      restore(target, () => {
        // 読み直したマップを描いた後に移す。戻した帯でマップが伸び、先に移すと見出しが画面の外へ押し出されるため。
        // 読み直しの答えは TanStack Query が setTimeout(0) でまとめて部品へ渡すので、その後ろに並べる
        setTimeout(() => {
          headingRef.current?.focus();
        }, 0);
      });
    },
    // 戻している最中のまとまりの ID。無ければ undefined
    restoringId: mutation.isPending ? mutation.variables.deleteGroupId : undefined,
    // Banner に出す誤り。無ければ null
    bannerText: banner(),
    // 誤りの Banner の ref に渡す（受ける要素は tabIndex={-1} にする）
    focusError,
    // 「削除した動画」の見出しに渡す（tabIndex={-1} にする）
    headingRef,
  };
}

export type VideoRestore = ReturnType<typeof useVideoRestore>;
