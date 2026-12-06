import { useEffect, useRef, useState } from "react";
import type { ReactNode, RefObject } from "react";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import { SearchIcon } from "@learning-tree/ui/icons/search";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectCard } from "./project-card";
import { ProjectDeleteDialog } from "./project-delete-dialog";
import { filterAndSort, projectSorts } from "./project-sort";
import type { ProjectSort } from "./project-sort";

type ProjectListProps = {
  projects: readonly ProjectResponse[];
  // 見出しの行の検索の欄に入れた言葉
  query: string;
  // 削除できた後に、フォーカスを移す先。一覧が残れば検索の欄、空になれば「プロジェクトを作る」
  searchRef: RefObject<HTMLInputElement | null>;
  createLinkRef: RefObject<HTMLAnchorElement | null>;
};

type ProjectGridProps = {
  projects: readonly ProjectResponse[];
  query: string;
  onDelete: (project: ProjectResponse) => void;
};

// 空の表示を、デザインと同じく枠のある面に乗せる
function EmptyPanel({ children }: { children: ReactNode }) {
  return <div className="rounded-lg border border-border bg-card p-6">{children}</div>;
}

// 並び順と、絞り込んだカードの格子。格子は右の領域の幅で1〜3列にする（デザインの1枚の最小の幅 320px に合わせる）
function ProjectGrid({ projects, query, onDelete }: ProjectGridProps) {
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
        <EmptyPanel>
          <EmptyState
            icon={<SearchIcon className="size-8" />}
            title="名前に合うプロジェクトはありません"
            description="検索の言葉を変えてお試しください。"
          />
        </EmptyPanel>
      ) : (
        <ul aria-label="プロジェクトの一覧" className="grid grid-cols-1 gap-6 @2xl:grid-cols-2 @5xl:grid-cols-3">
          {shown.map((project) => (
            <ProjectCard key={project.id} project={project} onDelete={onDelete} />
          ))}
        </ul>
      )}
    </div>
  );
}

// 並び順とカードの一覧。絞り込みと並べ替えは、中核から受けた全件を画面で行う
// 1つも無いときは、並び順を出さずに作り方を示す（ui.md の「一覧が0件なら作り方を示す」）
// 削除の確かめは「…」のメニューから開き、閉じると「…」のボタンへフォーカスが戻る。削除できたときはそのボタンが
// カードごと無くなるので、一覧から消えた後に、検索の欄（一覧が空になったら「プロジェクトを作る」）へフォーカスを移す
export function ProjectList({ projects, query, searchRef, createLinkRef }: ProjectListProps) {
  // 削除の確かめを開いているプロジェクト。閉じているときは null
  const [deleting, setDeleting] = useState<ProjectResponse | null>(null);
  // 削除できて、一覧から消えるのを待っているプロジェクトの ID
  const deletedId = useRef<string | null>(null);

  // 確かめが閉じていて、消したプロジェクトが一覧から消えていたら（どちらが先に描かれても）フォーカスを移す。
  // 確かめが開いている間は、ほかの場所にフォーカスを移せないので待つ
  useEffect(() => {
    const id = deletedId.current;
    if (id === null || deleting !== null || projects.some((project) => project.id === id)) {
      return;
    }
    deletedId.current = null;
    (projects.length === 0 ? createLinkRef.current : searchRef.current)?.focus();
  }, [projects, deleting, createLinkRef, searchRef]);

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
        <EmptyPanel>
          <EmptyState
            icon={<FolderTreeIcon className="size-8" />}
            title="プロジェクトはまだありません"
            description="「プロジェクトを作る」から始めてください。"
          />
        </EmptyPanel>
      ) : (
        <ProjectGrid projects={projects} query={query} onDelete={setDeleting} />
      )}
      {dialog}
    </>
  );
}
