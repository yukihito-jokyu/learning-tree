import { useQuery } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { projectListQueryOptions } from "../../queries/project";
import { ProjectHeader } from "./project-header";

// プロジェクトの画面。一覧の読み取り（op=projects）からこの ID の行を探して名前を出す
// マップ（帯のマップと再生の枠）は #51 で作る。今は見出しの行と「動画を作る」だけを出す
export function ProjectScreen() {
  const { projectId } = useParams({ from: "/projects/$projectId/" });
  const { data, error, isPending, refetch } = useQuery(projectListQueryOptions());

  if (isPending) {
    return (
      <div className="flex flex-col gap-2 p-8">
        <Skeleton className="h-9 w-1/3" />
      </div>
    );
  }
  if (error !== null) {
    const text = errorMessage(error);
    return (
      <div className="p-8">
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => {
            void refetch();
          }}
        />
      </div>
    );
  }
  const project = data.find((item) => item.id === projectId);
  if (project === undefined) {
    return (
      <div className="p-8">
        <EmptyState
          icon={<CircleAlertIcon className="size-8" />}
          title="プロジェクトが見つかりませんでした。"
          description="プロジェクトの一覧から選び直してください。"
          action={
            <Link to="/projects" className={buttonVariants()}>
              プロジェクトの一覧へ
            </Link>
          }
        />
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-5 p-8">
      <ProjectHeader project={project} />
      <p className="text-body text-muted-foreground">マップはまだ作っていません。</p>
    </div>
  );
}
