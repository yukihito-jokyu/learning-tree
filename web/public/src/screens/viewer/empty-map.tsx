import { EmptyState } from "@learning-tree/ui/components/empty-state";
import { PlayIcon } from "@learning-tree/ui/icons/play";
import { ViewerHeader } from "./viewer-header";

// 公開中の動画が1本も無いときの、動画とマップの画面
export function EmptyMap({ name }: { name: string }) {
  return (
    <div className="flex flex-col gap-6">
      <ViewerHeader name={name} />
      <EmptyState
        icon={<PlayIcon className="size-8" />}
        title="公開中の動画はまだありません。"
        description="持ち主が動画を公開すると、ここで見られます。"
      />
    </div>
  );
}
