import { Button } from "@learning-tree/ui/components/button";

type PublishLinkProps = {
  pageUrl: string;
  onCopy: () => void;
};

// 公開リンクとコピーのボタン（デザインの Publish.dc.html の「公開リンク」）
export function PublishLink({ pageUrl, onCopy }: PublishLinkProps) {
  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-caption font-bold">公開リンク</span>
      <div className="flex items-center gap-2">
        <span className="flex h-11 min-w-0 grow items-center overflow-hidden rounded-md border border-border bg-background px-3 text-label whitespace-nowrap">
          {pageUrl}
        </span>
        <Button variant="outline" onClick={onCopy}>
          コピーする
        </Button>
      </div>
    </div>
  );
}
