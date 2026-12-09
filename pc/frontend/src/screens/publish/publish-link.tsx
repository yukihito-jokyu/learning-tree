import { Button } from "@learning-tree/ui/components/button";

type PublishLinkProps = {
  pageUrl: string;
  onCopy: () => void;
  // 外のブラウザーで公開ページを開く
  onOpen: () => void;
};

// 公開リンクとコピーのボタンと「公開ページで見る」（デザインの Publish.dc.html の「公開リンク」）
export function PublishLink({ pageUrl, onCopy, onOpen }: PublishLinkProps) {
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
      <a
        href={pageUrl}
        className="self-start text-label text-link underline-offset-4 hover:underline"
        onClick={(event) => {
          // アプリの中で開かず、外のブラウザーで開く
          event.preventDefault();
          onOpen();
        }}
      >
        公開ページで見る
      </a>
    </div>
  );
}
