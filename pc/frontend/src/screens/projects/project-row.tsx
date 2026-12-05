import { Link } from "@tanstack/react-router";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectLink } from "./project-link";

type ProjectRowProps = {
  project: ProjectResponse;
  onDelete: (project: ProjectResponse) => void;
};

// 一覧の1行。行を押すとプロジェクトの画面を開き、右の「直す」で名前と説明を直す画面を、「削除」で削除の確かめを開く
export function ProjectRow({ project, onDelete }: ProjectRowProps) {
  return (
    <li className="flex items-center gap-2 border-t border-border pr-3">
      <ProjectLink
        to="/projects/$projectId"
        params={{ projectId: project.id }}
        icon={<FolderTreeIcon />}
        label={project.name}
        description={project.description}
        className="min-w-0 flex-1 border-t-0"
      />
      <Link
        to="/projects/$projectId/edit"
        params={{ projectId: project.id }}
        aria-label={`${project.name}の名前と説明を直す`}
        className={buttonVariants({ variant: "outline" })}
      >
        直す
      </Link>
      <Button
        variant="outline"
        aria-label={`${project.name}を削除する`}
        onClick={() => {
          onDelete(project);
        }}
      >
        削除
      </Button>
    </li>
  );
}
