import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { GlobeIcon } from "@learning-tree/ui/icons/globe";
import type { PublicationResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { PublicationTable } from "./publication-table";
import { PublishPanel } from "./publish-panel";

type PublishContentProps = {
  publications: PublicationResponse[];
  // 選んだプロジェクト。まだ選んでいないか一覧から無くなったら、先頭を選ぶ
  selectedId: string | null;
  onSelect: (projectId: string) => void;
};

// 読み込んだ公開の一覧。左に表、右に選んだプロジェクトの欄を並べる。プロジェクトが無ければ空の表示にする
export function PublishContent({ publications, selectedId, onSelect }: PublishContentProps) {
  const selected = publications.find((publication) => publication.projectId === selectedId) ?? publications[0];
  if (selected === undefined) {
    return (
      <EmptyState
        icon={<GlobeIcon className="size-8" />}
        title="プロジェクトはまだありません。"
        description="プロジェクトを作ると、ここから公開できます。"
      />
    );
  }
  return (
    <div className="flex flex-wrap items-start gap-6">
      <section
        aria-label="プロジェクトの公開状態"
        className="min-w-0 grow-999 basis-130 overflow-x-auto rounded-lg border border-border bg-card"
      >
        <PublicationTable publications={publications} selectedId={selected.projectId} onSelect={onSelect} />
      </section>
      {/* プロジェクトを替えたら、欄の値と1度だけ示す合言葉を初めからにする */}
      <PublishPanel key={selected.projectId} publication={selected} />
    </div>
  );
}
