import { ErrorState } from "@learning-tree/ui/components/error-state";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import type { ErrorText } from "../../error-messages";
import { BackToTop } from "./back-to-top";

// マップを読めなかったとき（公開していない・取り次ぎ役につながらないなど）の表示。狭い幅では上に戻るリンクを置く
export function LoadError({ text, onRetry }: { text: ErrorText; onRetry: () => void }) {
  return (
    <div className="flex flex-col gap-4">
      <BackToTop />
      <ErrorState
        icon={<CircleAlertIcon className="size-8" />}
        title={text.title}
        description={text.description}
        onRetry={onRetry}
      />
    </div>
  );
}
