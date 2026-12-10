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

type FixLinkProps = { projectId: string; video: { id: string; state: string; failed: boolean } };

// 動画の画面の「手直しする」（ui.md の「スマホアプリ 手直し」の入口。PC の「…」の「手直しする」と同じ文）。完了の動画にだけ置き、
// 手直しの画面へ移る
export function FixLink({ projectId, video }: FixLinkProps) {
  if (video.state !== "ready" || video.failed) {
    return null;
  }
  return (
    <Link
      to="/projects/$projectId/videos/$videoId/fix"
      params={{ projectId, videoId: video.id }}
      className={buttonVariants({ variant: "outline" })}
    >
      手直しする
    </Link>
  );
}
