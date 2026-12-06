import { useEffect, useRef, useState } from "react";
import type { RefObject } from "react";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectDeleteDialog } from "./project-delete-dialog";
import { ProjectEditDialog } from "./project-edit-dialog";
import { ProjectEmptyPanel } from "./project-empty-panel";
import { ProjectGrid } from "./project-grid";

type ProjectListProps = {
  projects: readonly ProjectResponse[];
  // 見出しの行の検索の欄に入れた言葉
  query: string;
  // 削除できた後に、フォーカスを移す先。一覧が残れば検索の欄、空になれば「プロジェクトを作る」
  searchRef: RefObject<HTMLInputElement | null>;
  createButtonRef: RefObject<HTMLButtonElement | null>;
};

// 「…」のメニューから開いているモーダル。project は開いたときの内容
type OpenDialog = { kind: "edit"; project: ProjectResponse } | { kind: "delete"; project: ProjectResponse } | null;

// 並び順とカードの一覧。絞り込みと並べ替えは、中核から受けた全件を画面で行う
// 1つも無いときは、並び順を出さずに作り方を示す（ui.md の「一覧が0件なら作り方を示す」）
// 直すモーダルと削除の確かめは「…」のメニューから開き、閉じると「…」のボタンへフォーカスが戻る。削除できたときはそのボタンが
// カードごと無くなるので、一覧から消えた後に、検索の欄（一覧が空になったら「プロジェクトを作る」）へフォーカスを移す
export function ProjectList({ projects, query, searchRef, createButtonRef }: ProjectListProps) {
  const [dialog, setDialog] = useState<OpenDialog>(null);
  // 削除できて、一覧から消えるのを待っているプロジェクトの ID
  const deletedId = useRef<string | null>(null);

  // 確かめが閉じていて、消したプロジェクトが一覧から消えていたら（どちらが先に描かれても）フォーカスを移す。
  // 確かめが開いている間は、ほかの場所にフォーカスを移せないので待つ
  useEffect(() => {
    const id = deletedId.current;
    if (id === null || dialog !== null || projects.some((project) => project.id === id)) {
      return;
    }
    deletedId.current = null;
    (projects.length === 0 ? createButtonRef.current : searchRef.current)?.focus();
  }, [projects, dialog, createButtonRef, searchRef]);

  const close = () => {
    setDialog(null);
  };

  const openDialog = () => {
    if (dialog === null) {
      return null;
    }
    const { project } = dialog;
    if (dialog.kind === "edit") {
      // 一覧を読み直したら新しい内容と版で欄を作り直す。別の場所で消されて一覧に無ければ、開いたときの内容のまま出し、
      // 保存したときに PROJECT_NOT_FOUND を Banner で出す
      const current = projects.find((item) => item.id === project.id) ?? project;
      return <ProjectEditDialog key={project.id} project={current} onClose={close} />;
    }
    return (
      <ProjectDeleteDialog
        key={project.id}
        project={project}
        onClose={close}
        onDeleted={() => {
          deletedId.current = project.id;
          close();
        }}
      />
    );
  };

  // モーダルは、一覧が空になっても同じ場所に置いたままにする（作り直すと、最後の1つを削除できたことの知らせが届かないため）
  return (
    <>
      {projects.length === 0 ? (
        <ProjectEmptyPanel>
          <EmptyState
            icon={<FolderTreeIcon className="size-8" />}
            title="プロジェクトはまだありません"
            description="「プロジェクトを作る」から始めてください。"
          />
        </ProjectEmptyPanel>
      ) : (
        <ProjectGrid
          projects={projects}
          query={query}
          onEdit={(project) => {
            setDialog({ kind: "edit", project });
          }}
          onDelete={(project) => {
            setDialog({ kind: "delete", project });
          }}
        />
      )}
      {openDialog()}
    </>
  );
}
