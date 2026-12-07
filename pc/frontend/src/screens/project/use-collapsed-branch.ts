import { useRef, useState } from "react";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { ErrorText } from "../../error-messages";
import { errorMessage } from "../../error-messages";
import {
  useCollapseAllCollapsedBranchMutation,
  useCollapseCollapsedBranchMutation,
  useExpandCollapsedBranchMutation,
} from "../../queries/collapsed-branch";

// マップの枝を折りたたむ・開く判断（ui.md の「ツリー」の折りたたみの印と「すべて閉じる」）。押した枝が閉じていれば開き、
// 開いていれば閉じる。送っている間に押されたものは捨てる（答えで読み直す前の古い開き閉じで、同じ枝を2回送らないため）。
// 断られたら誤りの文を返し、次に押したときに消す。開き閉じは答えの後に読み直した一覧（collapsed）で見せる
export function useCollapsedBranch(projectId: string) {
  const collapse = useCollapseCollapsedBranchMutation();
  const expand = useExpandCollapsedBranchMutation();
  const collapseAllBranches = useCollapseAllCollapsedBranchMutation();
  const [error, setError] = useState<unknown>(null);
  // 送っている間か。押した直後の2回目も止めるよう、描き直しを待たない ref で持つ
  const sending = useRef(false);

  const run = async (send: () => Promise<void>) => {
    if (sending.current) {
      return;
    }
    sending.current = true;
    setError(null);
    try {
      await send();
    } catch (error_) {
      setError(error_);
    } finally {
      sending.current = false;
    }
  };

  // video は枝の先の派生
  const toggle = (video: VideoResponse) =>
    run(() =>
      video.collapsed
        ? expand.mutateAsync({ projectId, videoId: video.id })
        : collapse.mutateAsync({ projectId, videoId: video.id }),
    );

  const collapseAll = () => run(() => collapseAllBranches.mutateAsync({ projectId }));

  const errorText: ErrorText | null = error === null ? null : errorMessage(error);

  return { toggle, collapseAll, errorText };
}
