import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { PlusIcon } from "@learning-tree/ui/icons/plus";
import { templateListQueryOptions } from "../../queries/template";
import { RefetchErrorBanner, TemplatesLoadError } from "./templates-load-error";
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
    // 読み直しに失敗しても、読めた一覧があれば区画を残す（保存していない変更を消さない）
    if (data === undefined) {
      return <TemplatesLoadError error={error} onRetry={() => void refetch()} />;
    }
    return (
      <>
        {error !== null && <RefetchErrorBanner error={error} onRetry={() => void refetch()} />}
        <TemplateWorkspace templates={data} />
      </>
    );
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
