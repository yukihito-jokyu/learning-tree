import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { Button } from "@learning-tree/ui/components/button";
import { PlusIcon } from "@learning-tree/ui/icons/plus";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { VideoCreateDialog } from "./video-create-dialog";

type ProjectHeaderProps = {
  project: ProjectResponse;
};

// 見出しの行。左に「プロジェクト / 名前」の現在地と名前の題、右に「動画を作る」を置く（デザインの BandMapD.dc.html）。
// 「動画を作る」で動画を作るモーダルを開く
export function ProjectHeader({ project }: ProjectHeaderProps) {
  const [creating, setCreating] = useState(false);

  return (
    <div className="flex flex-wrap items-center gap-4">
      <div className="mr-auto flex flex-col gap-1">
        <nav aria-label="現在地" className="text-caption text-muted-foreground">
          <Link to="/projects" className="text-link underline-offset-4 hover:underline">
            プロジェクト
          </Link>{" "}
          / {project.name}
        </nav>
        <h1 className="text-title">{project.name}</h1>
      </div>
      <Button
        onClick={() => {
          setCreating(true);
        }}
      >
        <PlusIcon className="size-5" />
        動画を作る
      </Button>
      {creating ? (
        <VideoCreateDialog
          project={project}
          onClose={() => {
            setCreating(false);
          }}
        />
      ) : null}
    </div>
  );
}
