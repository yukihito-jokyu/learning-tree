import { Link } from "@tanstack/react-router";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";

// 直すテンプレートが一覧に無い（削除された・住所が違う）ときに出す
export function TemplateNotFound() {
  return (
    <EmptyState
      icon={<CircleAlertIcon className="size-8" />}
      title="テンプレートが見つかりませんでした。"
      description="テンプレートの一覧から選び直してください。"
      action={
        <Link to="/templates" className={buttonVariants()}>
          テンプレートの一覧へ
        </Link>
      }
    />
  );
}
