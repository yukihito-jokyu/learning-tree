import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { closeRequestSent } from "../request/request-draft";
import { cuttable } from "../request/request-time";

type DeriveLinkProps = { projectId: string; video: { id: string; state: string; durationMs: number } };

// 動画の画面の「派生を頼む」（ui.md の「スマホアプリ プロジェクトと動画」の「派生を頼むと「スマホアプリ 頼む」の派生の入力へ移る」）。
// 切り出せる（完了の）動画にだけ置く。前に送った後の表示が残っていれば閉じ、入力を示す
export function DeriveLink({ projectId, video }: DeriveLinkProps) {
  if (!cuttable(video)) {
    return null;
  }
  return (
    <Link
      to="/request"
      search={{ kind: "derive", projectId, videoId: video.id }}
      className={buttonVariants()}
      onClick={closeRequestSent}
    >
      派生を頼む
    </Link>
  );
}
