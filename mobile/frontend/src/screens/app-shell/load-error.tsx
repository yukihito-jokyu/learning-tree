import { Link } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { Button, buttonVariants } from "@learning-tree/ui/components/button";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { loadErrorKind } from "./load-error-kind";

type LoadErrorProps = {
  error: unknown;
  onRetry: () => void;
};

// PC の記録を読めなかったときの表示（ui.md の「スマホアプリ プロジェクトと動画」の表示状態。デザインの「PCとつながっていません」の帯と
// 「設定を開く」）。設定からつなぐと直る誤りは帯と「設定を開く」、PC がつながっていないときは帯と「もう一度読み込む」と「設定を開く」、
// ほかの誤りは読み直しだけを出す
export function LoadError({ error, onRetry }: LoadErrorProps) {
  const text = errorMessage(error);
  const kind = loadErrorKind(error);
  if (kind === "retry") {
    return (
      <ErrorState
        icon={<CircleAlertIcon className="size-8" />}
        title={text.title}
        description={text.description}
        onRetry={onRetry}
      />
    );
  }
  return (
    <div className="flex flex-col gap-3">
      <Banner kind="destructive" title={text.title} description={text.description} />
      <div className="flex flex-wrap gap-2">
        {kind === "offline" ? <Button onClick={onRetry}>もう一度読み込む</Button> : null}
        <Link to="/settings" className={buttonVariants({ variant: "outline" })}>
          設定を開く
        </Link>
      </div>
    </div>
  );
}
