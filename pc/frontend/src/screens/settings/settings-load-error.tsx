import { ErrorState } from "@learning-tree/ui/components/error-state";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";

type SettingsLoadErrorProps = {
  error: unknown;
  onRetry: () => void;
};

// 設定の画面と設定 › 声の画面で、中核から読めなかったときに出す ErrorState。題と説明はエラーのコードの文にする
export function SettingsLoadError({ error, onRetry }: SettingsLoadErrorProps) {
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
