import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import { ProjectDeleteDialog } from "./project-delete-dialog";
import { ProjectEditDialog } from "./project-edit-dialog";
import { ProjectEmptyPanel } from "./project-empty-panel";
import { ProjectGrid } from "./project-grid";
import { useProjectList } from "./use-project-list";
import type { ProjectListOptions } from "./use-project-list";

type ProjectListProps = ProjectListOptions & {
  // 見出しの行の検索の欄に入れた言葉
  query: string;
};

// 並び順とカードの一覧。絞り込みと並べ替えは、中核から受けた全件を画面で行う
// 1つも無いときは、並び順を出さずに作り方を示す（ui.md の「一覧が0件なら作り方を示す」）
// 直すモーダルと削除の確かめは「…」のメニューから開く。判断は use-project-list.ts
export function ProjectList({ query, ...options }: ProjectListProps) {
  const { projects } = options;
  const { dialog, openEdit, openDelete, close, deleted } = useProjectList(options);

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
          deleted(project);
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
        <ProjectGrid projects={projects} query={query} onEdit={openEdit} onDelete={openDelete} />
      )}
      {openDialog()}
    </>
  );
}
