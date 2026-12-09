import { useQuery } from "@tanstack/react-query";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";
import { errorMessage } from "../../error-messages";
import { projectListQueryOptions } from "../../queries/project";
import { ProjectCard } from "./project-card";

// 公開ページのトップ（デザインの WebHome.dc.html）。題の下に、誰でも見られる公開中のプロジェクトのカードを並べる。
// 格子は 1枚の最小の幅 320px（デザイン）に合わせて、狭い幅では1列に積む
export function ProjectsScreen() {
  const { data, error, isPending, refetch } = useQuery(projectListQueryOptions());

  const body = () => {
    if (isPending) {
      return (
        <div className="grid grid-cols-1 gap-6 @2xl:grid-cols-2 @5xl:grid-cols-3">
          <Skeleton className="h-24 rounded-xl" />
          <Skeleton className="h-24 rounded-xl" />
        </div>
      );
    }
    if (error !== null) {
      const text = errorMessage(error);
      return (
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => {
            void refetch();
          }}
        />
      );
    }
    if (data.projects.length === 0) {
      return (
        <div className="rounded-lg border border-border bg-card p-6">
          <EmptyState
            icon={<FolderTreeIcon className="size-8" />}
            title="公開中のプロジェクトはありません"
            description="持ち主が公開すると、ここに並びます。"
          />
        </div>
      );
    }
    return (
      <ul aria-label="公開中のプロジェクト" className="grid grid-cols-1 gap-6 @2xl:grid-cols-2 @5xl:grid-cols-3">
        {data.projects.map((project) => (
          <ProjectCard key={project.slug} project={project} />
        ))}
      </ul>
    );
  };

  return (
    <div className="@container flex flex-col gap-7">
      <div className="flex flex-col gap-1">
        <h1 className="text-title">公開中のプロジェクト</h1>
        <p className="text-label text-muted-foreground">
          気になった用語から派生した動画を、元の動画とつなげて見られます。
        </p>
      </div>
      {body()}
    </div>
  );
}
