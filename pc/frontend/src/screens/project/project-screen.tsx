import { useParams } from "@tanstack/react-router";
import { useEffect } from "react";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { useOpenProjectMutation } from "../../queries/project";

// プロジェクトの画面。開いた時刻を残し（一覧の最近開いた順に使う）、名前を出す
// マップ（帯のマップと再生の枠）を作るまでの仮で、見出しだけを出す
export function ProjectScreen() {
  const { projectId } = useParams({ from: "/projects/$projectId/" });
  const { mutate, data, error, isPending, isIdle } = useOpenProjectMutation();

  useEffect(() => {
    mutate(projectId);
  }, [mutate, projectId]);

  if (isIdle || isPending) {
    return (
      <div className="flex flex-col gap-2 p-8">
        <Skeleton className="h-9 w-1/3" />
      </div>
    );
  }
  if (error !== null || data === null || data === undefined) {
    const text = errorMessage(error);
    return (
      <div className="p-8">
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => {
            mutate(projectId);
          }}
        />
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-2 p-8">
      <h1 className="text-title">{data.name}</h1>
      <p className="text-body text-muted-foreground">マップはまだ作っていません。</p>
    </div>
  );
}
