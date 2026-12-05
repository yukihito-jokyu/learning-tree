import type { ReactNode } from "react";
import { Button } from "@learning-tree/ui/components/button";

// 晴天の ErrorState（rules 3.4）。一部だけ失敗したときは Banner を使う
type ErrorStateProps = {
  icon: ReactNode;
  // 何が起きたか
  title: string;
  // どうすればよいか
  description: string;
  onRetry: () => void;
};

export function ErrorState({ icon, title, description, onRetry }: ErrorStateProps) {
  return (
    <div className="flex flex-col items-center gap-4 p-8 text-center" role="alert">
      <div className="rounded-xl bg-destructive-soft p-4 text-destructive">{icon}</div>
      <p className="text-subheading">{title}</p>
      <p className="text-label text-muted-foreground">{description}</p>
      <Button type="button" onClick={onRetry}>
        もう一度読み込む
      </Button>
    </div>
  );
}
