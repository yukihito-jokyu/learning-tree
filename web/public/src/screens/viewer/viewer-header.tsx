import { Badge } from "@learning-tree/ui/components/badge";
import { BackToTop } from "./back-to-top";

// 動画とマップの上の見出し（デザインの WebViewer の「学習ツリーで公開中」「見るだけ」とプロジェクトの名前）。狭い幅では上に戻るリンクを置く
export function ViewerHeader({ name }: { name: string }) {
  return (
    <>
      <BackToTop />
      <div className="flex flex-col gap-1">
        <p className="flex flex-wrap items-center gap-2 text-label text-muted-foreground">
          学習ツリーで公開中
          <Badge>見るだけ</Badge>
        </p>
        <h1 className="text-title break-words">{name}</h1>
      </div>
    </>
  );
}
