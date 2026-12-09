import { useQuery } from "@tanstack/react-query";
import { Badge } from "@learning-tree/ui/components/badge";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { FolderIcon } from "@learning-tree/ui/icons/folder";
import { projectListQueryOptions } from "../../queries/project";
import { LoadError } from "../app-shell/load-error";
import { RowLink } from "../app-shell/row-link";
import { projectMeta } from "../project/video-text";

// 読み込み中に並べる行の数（デザインの一覧の行の数）
const skeletonRows = 4;

// スマホアプリのプロジェクトの一覧（ui.md の「スマホアプリ プロジェクトと動画」、デザインの PhoneRequest2.dc.html のプロジェクト）。
// 最上位の画面なので、題を左に置く（mobile-implement の patterns 5）。PC の画面と同じく最近開いた順に並ぶ。
// 行はデザインどおり名前と「動画 N本」で、作成中の動画があれば「作成中」の札を付ける（人が決めた（2026-12-09、PR #260 の質問で答えた））
export function ProjectsScreen() {
  const projects = useQuery(projectListQueryOptions());

  const body = () => {
    if (projects.isPending) {
      return (
        <div className="flex flex-col gap-2">
          {Array.from({ length: skeletonRows }, (_, i) => (
            <Skeleton key={i} className="h-14 w-full" />
          ))}
        </div>
      );
    }
    if (projects.isError) {
      return <LoadError error={projects.error} onRetry={() => void projects.refetch()} />;
    }
    const items = projects.data?.items ?? [];
    if (items.length === 0) {
      return (
        <EmptyState
          icon={<FolderIcon className="size-10" />}
          title="プロジェクトはまだありません"
          description="PCでプロジェクトを作ると、ここに出ます。"
        />
      );
    }
    return (
      <ul className="flex flex-col">
        {items.map((project) => (
          <li key={project.id}>
            <RowLink
              to="/projects/$projectId"
              params={{ projectId: project.id }}
              icon={<FolderIcon />}
              label={project.name}
              description={projectMeta(project)}
              aside={project.making ? <Badge kind="warning">作成中</Badge> : undefined}
              className="px-0"
            />
          </li>
        ))}
      </ul>
    );
  };

  return (
    <main className="flex flex-col gap-4 px-5 pt-5 pb-6">
      <h1 className="text-title">プロジェクト</h1>
      {body()}
    </main>
  );
}
