import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { FieldError } from "@learning-tree/ui/components/field-error";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import type {
  ProjectResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { formatCutTime, formatDuration } from "./request-time";

const percent = 100;
const errorId = "request-parent-error";

type DeriveSourceProps = {
  project: ProjectResponse;
  parent: VideoResponse | undefined;
  loading: boolean;
  // 時刻の欄の値が切り出せるなら、そのミリ秒。帯に印を置く
  cutTimeMs: number | null;
  error: string | undefined;
  // 動画を選ぶリンクに付ける。動画を選んでいないまま送ったときに移る
  linkRef: (element: HTMLElement | null) => void;
};

// 派生の切り出し元（デザインの PhoneRequest2.dc.html の、プロジェクト・元の動画・題・時刻の帯と「変える」）。
// 動画を選んでいなければ、動画を選ぶ画面へのリンクを置く
export function DeriveSource({ project, parent, loading, cutTimeMs, error, linkRef }: DeriveSourceProps) {
  if (loading) {
    return <Skeleton className="h-36 w-full" />;
  }
  const pick = (
    <Link
      ref={linkRef}
      to="/request/videos"
      search={{ projectId: project.id }}
      aria-describedby={error === undefined ? undefined : errorId}
      className={parent === undefined ? buttonVariants({ variant: "outline" }) : "text-label font-bold text-link"}
    >
      {parent === undefined ? "動画を選ぶ" : "変える"}
    </Link>
  );
  if (parent === undefined) {
    return (
      <div className="flex flex-col gap-2.5 rounded-xl border border-border bg-card p-3.5">
        <span className="text-caption text-muted-foreground">{project.name} · 元の動画</span>
        <p className="text-body">派生を頼む動画を選んでください。</p>
        {pick}
        {error === undefined ? null : <FieldError id={errorId} message={error} />}
      </div>
    );
  }
  const at = cutTimeMs === null ? null : (cutTimeMs / parent.durationMs) * percent;
  return (
    <div className="flex flex-col gap-2.5 rounded-xl border border-border bg-card p-3.5">
      <div className="flex items-center gap-2">
        <span className="min-w-0 flex-1 truncate text-caption text-muted-foreground">{project.name} · 元の動画</span>
        {pick}
      </div>
      <span className="text-body font-bold">{parent.title}</span>
      <svg aria-hidden="true" width="100%" height="30" className="overflow-visible">
        <rect x="0" y="8" width="100%" height="14" rx="5" className="fill-accent stroke-border" />
        {at === null ? null : (
          <circle cx={`${at}%`} cy="15" r="7.5" strokeWidth="3" className="fill-primary stroke-brand-edge" />
        )}
      </svg>
      <div className="flex justify-between text-caption text-muted-foreground">
        <span>00:00</span>
        <span className="font-bold text-link">
          {cutTimeMs === null ? "時刻を入れてください" : `${formatCutTime(cutTimeMs)} で切り出す`}
        </span>
        <span>{formatDuration(parent.durationMs)}</span>
      </div>
    </div>
  );
}
