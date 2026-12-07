import { useCallback, useRef, useSyncExternalStore } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { useRestoreVideoMutation } from "../../queries/video";
import type { RestoreTarget } from "../../queries/video";
import {
  forgetMissedRestore,
  getMissedRestore,
  markMissedRestoreShown,
  recordMissedRestore,
  subscribeMissedRestores,
} from "./missed-restores";

export type { RestoreTarget } from "../../queries/video";

// まとまりがもう無いとき（VIDEO_NOT_FOUND）の文。中核は戻すとまとまりの ID を空にするので、もう一度送るとこれになる。
// 題を変えるときの「動画が見つかりませんでした。」の説明（閉じて、マップを確かめる）は合わないので、元に戻すときの文にする
export const missingGroupMessage: ErrorText = {
  title: "元に戻す動画が見つかりませんでした。",
  description: "もう元に戻したか、30日を過ぎて消えたかもしれません。マップを確かめてください。",
};

// 戻せたことの知らせ。useMutation の側で呼ぶので、プロジェクトの画面を離れた後に削除の知らせから戻したときも出る
const showRestored = (target: RestoreTarget) => {
  showToast({ message: `「${target.title}」を元に戻しました` });
};

// 削除した動画を元に戻す判断（ui.md の「ツリー」の「削除した動画」と、「動画のメニュー」の削除の後の知らせの「元に戻す」）。
// 戻せたら知らせる。一覧の「元に戻す」から戻したときは、押した行が一覧から消えるので、フォーカスを「削除した動画」の見出しへ移す。
// 失敗は知らせで済ませず、「削除した動画」の Banner に出してフォーカスを移す（知らせから戻したときも同じ所に出す）。
// 画面で断られた誤りはこの部品の mutation.error から出し、画面を離れると消える。画面を離れている間に知らせから戻して
// 断られた誤りは missed-restores.ts に残し、次にそのプロジェクトへ入ったときに1回だけ出す
export function useVideoRestore(projectId: string) {
  const headingRef = useRef<HTMLHeadingElement>(null);
  const mutation = useRestoreVideoMutation({
    onRestored: showRestored,
    // 見出しが無ければ、この部品はもう外れている（画面を離れた後に知らせから押した）
    onFailed: (error) => {
      if (headingRef.current === null) {
        recordMissedRestore(projectId, error);
      }
    },
  });
  // この部品が描かれている間の1回の訪れ（作り直すまで同じ値）
  const visit = useRef(Symbol("visit")).current;
  const missedError = useSyncExternalStore(subscribeMissedRestores, () => getMissedRestore(projectId, visit));
  const shownError = mutation.error ?? missedError;

  // 誤りの文の ref に渡し、その文へフォーカスを移す（#196 の「誤りの文へフォーカスを移す」にそろえる）。
  // 離れている間の誤りを出したら、この訪れのものにする。出す誤りが替わるまで同じ関数にし、描き直すたびにフォーカスを奪わない
  const focusError = useCallback(
    (node: HTMLDivElement | null) => {
      if (node === null) {
        return;
      }
      if (missedError !== null && shownError === missedError) {
        markMissedRestoreShown(projectId, visit);
      }
      node.focus();
    },
    [projectId, visit, missedError, shownError],
  );

  const restore = (target: RestoreTarget, onRestored?: () => void) => {
    forgetMissedRestore(projectId);
    mutation.mutate(target, { onSuccess: onRestored });
  };

  const banner = (): ErrorText | null => {
    if (shownError === null) {
      return null;
    }
    return errorCode(shownError) === "VIDEO_NOT_FOUND" ? missingGroupMessage : errorMessage(shownError);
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
