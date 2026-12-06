import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { templateListQueryOptions } from "../../queries/template";
import { TemplateList } from "./template-list";

// テンプレートの画面。作ったテンプレートを種類ごとの一覧で出す
export function TemplatesScreen() {
  const { data, error, isPending, refetch } = useQuery(templateListQueryOptions());

  const body = () => {
    if (isPending) {
      return (
        <div className="flex flex-col gap-3">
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
    return <TemplateList templates={data} />;
  };

  return (
    <div className="flex max-w-300 flex-col gap-6 p-8">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-title">テンプレート</h1>
        <Link to="/templates/new" className={buttonVariants()}>
          テンプレートを作る
        </Link>
      </div>
      {body()}
    </div>
  );
}
