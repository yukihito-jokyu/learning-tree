import { Link } from "@tanstack/react-router";
import type { ProjectSummary } from "../../schemas/project";

type ProjectCardProps = {
  project: ProjectSummary;
};

// 一覧のカード1枚（デザインの WebHome.dc.html）。押すとプロジェクトの公開ページ（/p/<slug>。PC の Slug.PagePath と同じ住所）を開く。
// デザインのマップの縮図・説明・更新日・合言葉の印は、答えにその値が無い（合言葉の要るものは載らない）ので出さない
export function ProjectCard({ project }: ProjectCardProps) {
  return (
    <li>
      <Link
        to="/p/$slug"
        params={{ slug: project.slug }}
        className="flex h-full flex-col gap-1.5 rounded-xl border border-border bg-card p-5 text-foreground no-underline outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
      >
        <span className="text-heading break-words">{project.name}</span>
        <span className="text-label text-muted-foreground">動画 {project.video_count}本</span>
      </Link>
    </li>
  );
}
