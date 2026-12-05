import { useRef } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { projectListQueryOptions } from "../../queries/project";
import { ProjectList } from "./project-list";

// プロジェクトの画面。作ったプロジェクトの一覧を出し、1つを選ぶとそのプロジェクトの画面を開く
export function ProjectsScreen() {
  const { data, error, isPending, refetch } = useQuery(projectListQueryOptions());
  const createLinkRef = useRef<HTMLAnchorElement>(null);

  const body = () => {
    if (isPending) {
      return (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-11 w-80" />
          <Skeleton className="h-14 w-full" />
          <Skeleton className="h-14 w-full" />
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
    return <ProjectList projects={data} createLinkRef={createLinkRef} />;
  };

  return (
    <div className="flex max-w-300 flex-col gap-6 p-8">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-title">プロジェクト</h1>
        <Link ref={createLinkRef} to="/projects/new" className={buttonVariants()}>
          プロジェクトを作る
        </Link>
      </div>
      {body()}
    </div>
  );
}
