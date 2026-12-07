import { Link } from "@tanstack/react-router";
import { Menu, MenuItem, MenuSeparator } from "@learning-tree/ui/components/menu";
import { Tooltip } from "@learning-tree/ui/components/tooltip";
import { EllipsisIcon } from "@learning-tree/ui/icons/ellipsis";
import { GitBranchIcon } from "@learning-tree/ui/icons/git-branch";
import { PencilIcon } from "@learning-tree/ui/icons/pencil";
import { Trash2Icon } from "@learning-tree/ui/icons/trash-2";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectMenuLink } from "./project-menu-link";

type ProjectCardProps = {
  project: ProjectResponse;
  onEdit: (project: ProjectResponse) => void;
  onDelete: (project: ProjectResponse) => void;
};

// 一覧のカード1枚（デザインの ProjectList.dc.html）。カードを押すとプロジェクトの画面（マップ）を開く。
// 右上の「…」のメニューから、マップを開く・プロジェクトを直すモーダルを開く・削除の確かめを開く。
// デザインのカードの上の帯の縮図と、本数・更新日・作成中・公開中の表示は、中核にその値が無いので出さない
export function ProjectCard({ project, onEdit, onDelete }: ProjectCardProps) {
  return (
    <li className="relative">
      <Link
        to="/projects/$projectId"
        params={{ projectId: project.id }}
        className="flex h-full flex-col gap-2 rounded-xl border border-border bg-card p-5 text-foreground no-underline outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
      >
        {/* 右上の「…」と重ならないよう、題の右を空ける */}
        <span className="pr-10 text-heading break-words">{project.name}</span>
        {project.description === "" ? null : (
          <span className="text-label break-words text-muted-foreground">{project.description}</span>
        )}
      </Link>
      {/* カードの右上なので、吹き出しは右端にそろえて窓の外へはみ出さないようにする */}
      <Tooltip label={`${project.name}のメニュー`} align="end" className="absolute top-3 right-3">
        <Menu label={`${project.name}のメニュー`} icon={<EllipsisIcon />}>
          <ProjectMenuLink to="/projects/$projectId" params={{ projectId: project.id }} icon={<GitBranchIcon />}>
            マップを開く
          </ProjectMenuLink>
          <MenuItem
            icon={<PencilIcon />}
            onClick={() => {
              onEdit(project);
            }}
          >
            プロジェクトを直す
          </MenuItem>
          <MenuSeparator />
          <MenuItem
            destructive
            icon={<Trash2Icon />}
            onClick={() => {
              onDelete(project);
            }}
          >
            削除する
          </MenuItem>
        </Menu>
      </Tooltip>
    </li>
  );
}
