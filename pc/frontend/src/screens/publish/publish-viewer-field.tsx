import { Button } from "@learning-tree/ui/components/button";
import { Radio } from "@learning-tree/ui/components/radio";

const viewerOptions = [
  { value: "link", label: "リンクを知っている人", description: "検索には出ません" },
  { value: "passphrase", label: "合言葉を知っている人", description: "開くときに合言葉を聞きます" },
] as const;

type PublishViewerFieldProps = {
  projectId: string;
  viewer: string;
  onViewerChange: (viewer: string) => void;
  // 合言葉の「作り直す」を出すか
  canRenew: boolean;
  pending: boolean;
  onRenew: () => void;
};

// 見られる人の欄と、合言葉の「作り直す」（ui.md の項目）
export function PublishViewerField({
  projectId,
  viewer,
  onViewerChange,
  canRenew,
  pending,
  onRenew,
}: PublishViewerFieldProps) {
  return (
    <div className="flex flex-col gap-2">
      <Radio
        legend="見られる人"
        name={`publish-viewer-${projectId}`}
        options={viewerOptions}
        value={viewer}
        onValueChange={onViewerChange}
      />
      {canRenew ? (
        <Button variant="outline" className="self-start" pending={pending} onClick={onRenew}>
          合言葉を作り直す
        </Button>
      ) : null}
    </div>
  );
}
