import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { PlusIcon } from "@learning-tree/ui/icons/plus";
import { errorMessage } from "../../error-messages";
import { templateListQueryOptions } from "../../queries/template";
import { TemplateWorkspace } from "./template-workspace";

// テンプレートの画面。左に種類の切り替えと一覧、中に選んだテンプレートの編集、右に差し込める項目を出す
export function TemplatesScreen() {
  const { data, error, isPending, refetch } = useQuery(templateListQueryOptions());

  const body = () => {
    if (isPending) {
      return (
        <div className="flex gap-6">
          <Skeleton className="h-80 w-72" />
          <Skeleton className="h-80 flex-1" />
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
    return <TemplateWorkspace templates={data} />;
  };

  return (
    <div className="flex max-w-300 flex-col gap-6 p-8">
      <div className="flex flex-wrap items-center gap-4">
        <div className="mr-auto flex flex-col gap-0.5">
          <h1 className="text-title">テンプレート</h1>
          <p className="text-label text-muted-foreground">
            AI への指示文のひな形です。すべてのプロジェクトで共有し、プロジェクトごとに既定を選べます。
          </p>
        </div>
        <Link to="/templates/new" className={buttonVariants()}>
          <PlusIcon className="size-5" />
          テンプレートを作る
        </Link>
      </div>
      {body()}
    </div>
  );
}
