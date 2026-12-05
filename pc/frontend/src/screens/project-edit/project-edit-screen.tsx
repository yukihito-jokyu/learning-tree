import { useQuery } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { projectListQueryOptions, useUpdateProjectMutation } from "../../queries/project";
import { ProjectEditForm } from "./project-edit-form";

// プロジェクトの名前と説明を直す画面。一覧の読み取り（op=projects）からこの ID の行を探し、その版を送る
// 保存の答えで一覧を読み直す。REVISION_CONFLICT のときは読み直した新しい内容で欄を作り直す
export function ProjectEditScreen() {
  const { projectId } = useParams({ from: "/projects/$projectId/edit/" });
  const { data, error, isPending, refetch } = useQuery(projectListQueryOptions());
  // 欄を作り直しても誤りの表示（Banner）が残るよう、変更は欄の外で持つ
  const mutation = useUpdateProjectMutation();

  const body = () => {
    if (isPending) {
      return (
        <div className="flex flex-col gap-6">
          <Skeleton className="h-20 w-full" />
          <Skeleton className="h-20 w-full" />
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
    const project = data.find((item) => item.id === projectId);
    if (project === undefined) {
      return (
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
      );
    }
    // 版が変わったら（別の画面で直されて読み直したら）、新しい内容で欄を作り直す
    return <ProjectEditForm key={`${project.id}:${project.revision}`} project={project} mutation={mutation} />;
  };

  return (
    <div className="flex max-w-3xl flex-col gap-6 p-8">
      <h1 className="text-title">プロジェクトを直す</h1>
      {body()}
    </div>
  );
}
