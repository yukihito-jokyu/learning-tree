import type { UseQueryResult } from "@tanstack/react-query";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { voicePageQueryOptions } from "../../queries/voice";
import { SettingsLoadError } from "./settings-load-error";
import { VoiceContent } from "./voice-content";
import { VoiceCreatePanel } from "./voice-create-panel";

type VoiceBodyProps = {
  query: UseQueryResult<VoicePageResponse>;
  onRecheck: () => void;
};

// 読み込み中 → Skeleton、失敗 → ErrorState、それ以外 → 中身に分ける（rules 10.3）
function VoiceBody({ query, onRecheck }: VoiceBodyProps) {
  if (query.isPending) {
    return (
      <>
        <Skeleton className="h-72 w-full rounded-lg" />
        <Skeleton className="h-40 w-full rounded-lg" />
      </>
    );
  }
  if (query.isError) {
    return <SettingsLoadError error={query.error} onRetry={onRecheck} />;
  }
  return (
    <>
      <VoiceContent page={query.data} onRecheck={onRecheck} />
      {/* 声を作れない PC では区画を出さない（ui.md の「設定 › 声」）。中核も VoiceService.Add を断る */}
      {query.data.recommended.clone ? <VoiceCreatePanel page={query.data} /> : null}
    </>
  );
}

// 設定 › 声の画面。開くたびに声の画面の値（VoiceService.Page）を読み、上の「設定」で設定の画面へ戻る（デザインの Voice.dc.html）。
export function VoiceScreen() {
  const query = useQuery({
    ...voicePageQueryOptions(),
    // 画面を開くたびに読み直す（設計書の「設定 › 声」の更新通知）
    refetchOnMount: "always",
  });

  const recheck = () => {
    void query.refetch();
  };

  return (
    <div className="flex flex-col gap-6 p-8">
      <div className="flex flex-col gap-1.5">
        <nav aria-label="現在の場所" className="text-label">
          <Link to="/settings" className="text-link underline-offset-4 hover:underline">
            設定
          </Link>
          <span aria-hidden="true" className="text-muted-foreground">
            {" › "}
          </span>
          <span>声</span>
        </nav>
        <h1 className="text-title">声</h1>
      </div>
      <div className="flex w-full max-w-215 flex-col gap-6">
        <VoiceBody query={query} onRecheck={recheck} />
      </div>
    </div>
  );
}
