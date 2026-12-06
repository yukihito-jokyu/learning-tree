import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { errorMessage } from "../../error-messages";

// 一覧を読んでいる間。区画の代わりに出す
export function TemplatesLoading() {
  return (
    <div className="flex gap-6">
      <Skeleton className="h-80 w-72" />
      <Skeleton className="h-80 flex-1" />
    </div>
  );
}

// 一覧の読み直しの失敗。区画の上に出し、保存した中身も保存していない変更も画面に残したことを添える
export function RefetchErrorBanner({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const text = errorMessage(error);
  return (
    <div className="flex flex-wrap items-center gap-3">
      <Banner
        kind="destructive"
        className="min-w-0 flex-1"
        title="一覧を読み直せませんでした。"
        description={`${text.title}保存した中身と、保存していない変更は、そのまま画面に残しています。`}
      />
      <Button variant="outline" onClick={onRetry}>
        もう一度読み込む
      </Button>
    </div>
  );
}

// 一覧をまだ一度も読めていないときの誤り。区画の代わりに出す
export function TemplatesLoadError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const text = errorMessage(error);
  return (
    <ErrorState
      icon={<CircleAlertIcon className="size-8" />}
      title={text.title}
      description={text.description}
      onRetry={onRetry}
    />
  );
}
