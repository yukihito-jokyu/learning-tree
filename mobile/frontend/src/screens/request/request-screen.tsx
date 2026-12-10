import { useQuery } from "@tanstack/react-query";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { FolderIcon } from "@learning-tree/ui/icons/folder";
import { projectListQueryOptions } from "../../queries/project";
import { LoadError } from "../app-shell/load-error";
import { RequestPanel } from "./request-panel";

// 読み込み中に並べる欄の数
const skeletonFields = 4;

// スマホアプリの頼む画面（ui.md の「スマホアプリ 頼む」、デザインの PhoneRequest2.dc.html の頼む）。最上位の画面なので、題を左に置く。
// 種類・プロジェクト・派生の動画は住所の検索の値に持ち、動画の画面の「派生を頼む」と動画を選ぶ画面から渡す（人が決めた（2026-12-10、PR #270 の質問で答えた））
export function RequestScreen() {
  const search = useSearch({ from: "/request/" });
  const navigate = useNavigate({ from: "/request/" });
  const projects = useQuery(projectListQueryOptions());

  const body = () => {
    if (projects.isPending) {
      return (
        <div className="flex flex-col gap-3">
          {Array.from({ length: skeletonFields }, (_, i) => (
            <Skeleton key={i} className="h-16 w-full" />
          ))}
        </div>
      );
    }
    if (projects.isError) {
      return <LoadError error={projects.error} onRetry={() => void projects.refetch()} />;
    }
    const items = projects.data?.items ?? [];
    if (items.length === 0) {
      return (
        <EmptyState
          icon={<FolderIcon className="size-10" />}
          title="プロジェクトはまだありません"
          description="PCでプロジェクトを作ると、ここから動画を頼めます。"
        />
      );
    }
    return (
      <RequestPanel
        search={search}
        projects={items}
        onSearchChange={(next) => {
          void navigate({ search: next, replace: true });
        }}
      />
    );
  };

  return (
    <main className="flex flex-col gap-4 px-5 pt-5 pb-6">
      <h1 className="text-title">頼む</h1>
      {body()}
    </main>
  );
}
