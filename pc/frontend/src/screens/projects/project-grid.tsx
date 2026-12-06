import { useState } from "react";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { SearchIcon } from "@learning-tree/ui/icons/search";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectCard } from "./project-card";
import { ProjectEmptyPanel } from "./project-empty-panel";
import { filterAndSort, projectSorts } from "./project-sort";
import type { ProjectSort } from "./project-sort";

type ProjectGridProps = {
  projects: readonly ProjectResponse[];
  query: string;
  onEdit: (project: ProjectResponse) => void;
  onDelete: (project: ProjectResponse) => void;
};

// 並び順と、絞り込んだカードの格子。格子は右の領域の幅で1〜3列にする（デザインの1枚の最小の幅 320px に合わせる）
export function ProjectGrid({ projects, query, onEdit, onDelete }: ProjectGridProps) {
  const [sort, setSort] = useState<ProjectSort>("opened");

  const shown = filterAndSort(projects, query, sort);
  return (
    <div className="@container flex flex-col gap-5">
      <SegmentedControl
        legend="並び順"
        name="project-sort"
        options={projectSorts}
        value={sort}
        onValueChange={setSort}
        className="self-start"
      />
      {shown.length === 0 ? (
        <ProjectEmptyPanel>
          <EmptyState
            icon={<SearchIcon className="size-8" />}
            title="名前に合うプロジェクトはありません"
            description="検索の言葉を変えてお試しください。"
          />
        </ProjectEmptyPanel>
      ) : (
        <ul aria-label="プロジェクトの一覧" className="grid grid-cols-1 gap-6 @2xl:grid-cols-2 @5xl:grid-cols-3">
          {shown.map((project) => (
            <ProjectCard key={project.id} project={project} onEdit={onEdit} onDelete={onDelete} />
          ))}
        </ul>
      )}
    </div>
  );
}
