import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";

// 住所の ID のプロジェクトが一覧に無いとき（消した後に開いた住所など）
export function ProjectNotFound() {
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
