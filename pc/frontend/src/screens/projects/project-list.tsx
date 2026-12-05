import { useState } from "react";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { SearchField } from "@learning-tree/ui/components/search-field";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import { SearchIcon } from "@learning-tree/ui/icons/search";
import type { ProjectSummaryResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectLink } from "./project-link";
import { filterAndSort, projectSorts } from "./project-sort";
import type { ProjectSort } from "./project-sort";

type ProjectListProps = {
  projects: readonly ProjectSummaryResponse[];
};

// 名前の検索と並び順と一覧。絞り込みと並べ替えは、中核から受けた全件を画面で行う
// 1つも無いときは、検索の欄を出さずに作り方を示す（ui.md の「一覧が0件なら作り方を示す」）
export function ProjectList({ projects }: ProjectListProps) {
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<ProjectSort>("opened");

  if (projects.length === 0) {
    return (
      <EmptyState
        icon={<FolderTreeIcon className="size-8" />}
        title="プロジェクトはまだありません。"
        description="「プロジェクトを作る」から、名前を付けて最初のプロジェクトを作ってください。"
      />
    );
  }

  const shown = filterAndSort(projects, query, sort);
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <SearchField
          label="名前で探す"
          placeholder="名前で探す"
          value={query}
          onChange={(event) => {
            setQuery(event.target.value);
          }}
          className="w-80"
        />
        <SegmentedControl
          legend="並び順"
          name="project-sort"
          options={projectSorts}
          value={sort}
          onValueChange={setSort}
        />
      </div>
      {shown.length === 0 ? (
        <EmptyState
          icon={<SearchIcon className="size-8" />}
          title="名前に合うプロジェクトはありません。"
          description="ほかの言葉で探してください。"
        />
      ) : (
        <ul aria-label="プロジェクトの一覧" className="overflow-hidden rounded-lg border-b border-border bg-card">
          {shown.map((project) => (
            <li key={project.id}>
              <ProjectLink
                to="/projects/$projectId"
                params={{ projectId: project.id }}
                icon={<FolderTreeIcon />}
                label={project.name}
                description={project.description}
              />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
