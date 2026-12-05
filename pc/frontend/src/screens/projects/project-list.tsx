import { useEffect, useRef, useState } from "react";
import type { RefObject } from "react";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { SearchField } from "@learning-tree/ui/components/search-field";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import { SearchIcon } from "@learning-tree/ui/icons/search";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectDeleteDialog } from "./project-delete-dialog";
import { ProjectRow } from "./project-row";
import { filterAndSort, projectSorts } from "./project-sort";
import type { ProjectSort } from "./project-sort";

type ProjectListProps = {
  projects: readonly ProjectResponse[];
  // 最後の1つを削除して一覧が空になったときに、フォーカスを移す先（「プロジェクトを作る」）
  createLinkRef: RefObject<HTMLAnchorElement | null>;
};

type ProjectTableProps = {
  projects: readonly ProjectResponse[];
  searchRef: RefObject<HTMLInputElement | null>;
  onDelete: (project: ProjectResponse) => void;
};

// 検索の欄と並び順と、絞り込んだ一覧
function ProjectTable({ projects, searchRef, onDelete }: ProjectTableProps) {
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<ProjectSort>("opened");

  const shown = filterAndSort(projects, query, sort);
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <SearchField
          ref={searchRef}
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
            <ProjectRow key={project.id} project={project} onDelete={onDelete} />
          ))}
        </ul>
      )}
    </div>
  );
}

// 名前の検索と並び順と一覧。絞り込みと並べ替えは、中核から受けた全件を画面で行う
// 1つも無いときは、検索の欄を出さずに作り方を示す（ui.md の「一覧が0件なら作り方を示す」）
// 削除の確かめを閉じると、Dialog が開く前の「削除」のボタンへフォーカスを戻す。削除できたときはそのボタンが行ごと
// 無くなるので、一覧から消えた後に、検索の欄（一覧が空になったら「プロジェクトを作る」）へフォーカスを移す
export function ProjectList({ projects, createLinkRef }: ProjectListProps) {
  // 削除の確かめを開いているプロジェクト。閉じているときは null
  const [deleting, setDeleting] = useState<ProjectResponse | null>(null);
  // 削除できて、一覧から消えるのを待っているプロジェクトの ID
  const deletedId = useRef<string | null>(null);
  const searchRef = useRef<HTMLInputElement>(null);

  // 確かめが閉じていて、消したプロジェクトが一覧から消えていたら（どちらが先に描かれても）フォーカスを移す。
  // 確かめが開いている間は、ほかの場所にフォーカスを移せないので待つ
  useEffect(() => {
    const id = deletedId.current;
    if (id === null || deleting !== null || projects.some((project) => project.id === id)) {
      return;
    }
    deletedId.current = null;
    (projects.length === 0 ? createLinkRef.current : searchRef.current)?.focus();
  }, [projects, deleting, createLinkRef]);

  const dialog =
    deleting === null ? null : (
      <ProjectDeleteDialog
        key={deleting.id}
        project={deleting}
        onClose={() => {
          setDeleting(null);
        }}
        onDeleted={() => {
          deletedId.current = deleting.id;
          setDeleting(null);
        }}
      />
    );

  // 確かめは、一覧が空になっても同じ場所に置いたままにする（作り直すと、最後の1つを削除できたことの知らせが届かないため）
  return (
    <>
      {projects.length === 0 ? (
        <EmptyState
          icon={<FolderTreeIcon className="size-8" />}
          title="プロジェクトはまだありません。"
          description="「プロジェクトを作る」から、名前を付けて最初のプロジェクトを作ってください。"
        />
      ) : (
        <ProjectTable projects={projects} searchRef={searchRef} onDelete={setDeleting} />
      )}
      {dialog}
    </>
  );
}
