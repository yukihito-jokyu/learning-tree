import { useSearch } from "@tanstack/react-router";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";

// ログの場所。データのフォルダは infra/config の Load と同じ場所
const macLogPath = "~/Library/Application Support/learning-tree/logs/app.log";
const windowsLogPath = String.raw`%APPDATA%\learning-tree\logs\app.log`;

// 起動に失敗した画面。中核は登録されていないので、住所の理由（reason）だけを出す
export function StartupErrorScreen() {
  const { reason } = useSearch({ from: "/startup-error" });
  // Windows の窓（WebView2）は、利用者のエージェントの文字に Windows を含む
  const logPath = globalThis.navigator.userAgent.includes("Windows") ? windowsLogPath : macLogPath;

  return (
    <main className="flex min-h-screen items-center justify-center bg-background p-8 text-foreground">
      <div className="flex w-full max-w-xl flex-col gap-6" role="alert">
        <div className="flex items-center gap-3">
          <CircleAlertIcon className="size-8 shrink-0 text-destructive" />
          <h1 className="text-title">アプリの記録を開けませんでした</h1>
        </div>
        <p className="text-body text-muted-foreground">ログで理由を確かめてから、アプリを起動し直してください。</p>
        <dl className="flex flex-col gap-4">
          <div className="flex flex-col gap-1">
            <dt className="text-caption font-bold">理由</dt>
            <dd className="rounded-md bg-muted p-4 text-body break-all">
              {reason === "" ? "分かりませんでした" : reason}
            </dd>
          </div>
          <div className="flex flex-col gap-1">
            <dt className="text-caption font-bold">ログ</dt>
            <dd className="rounded-md bg-muted p-4 text-body break-all">{logPath}</dd>
          </div>
        </dl>
      </div>
    </main>
  );
}
