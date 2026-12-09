import { Link } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { buttonVariants } from "@learning-tree/ui/components/button";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { opensSettings } from "./load-error-kind";

type LoadErrorProps = {
  error: unknown;
  onRetry: () => void;
};

// PC の記録を読めなかったときの表示。PC とつながっていなければ、送れないことと設定からつなぐ方法を示す
// （ui.md の「スマホアプリ プロジェクトと動画」の表示状態。デザインの「PCとつながっていません」の帯と「設定を開く」）。
// ほかの誤りは、もう一度読み込めるようにする
export function LoadError({ error, onRetry }: LoadErrorProps) {
  const text = errorMessage(error);
  if (opensSettings(error)) {
    return (
      <div className="flex flex-col gap-3">
        <Banner kind="destructive" title={text.title} description={text.description} />
        <Link to="/settings" className={`${buttonVariants({ variant: "outline" })} self-start`}>
          設定を開く
        </Link>
      </div>
    );
  }
  return (
    <ErrorState
      icon={<CircleAlertIcon className="size-8" />}
      title={text.title}
      description={text.description}
      onRetry={onRetry}
    />
  );
}
