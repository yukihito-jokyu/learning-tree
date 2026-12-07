import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import type { ErrorText } from "../../error-messages";

type ProjectMapSummaryProps = {
  // 派生の本数と、閉じた枝で隠れずにマップに出ている派生の本数
  derivedCount: number;
  shownCount: number;
  onCollapseAll: () => void;
  // 開き閉じを保存できなかったときの誤りの文
  branchError: ErrorText | null;
};

// 帯のマップの上の行。派生の本数と表示中の本数（要件定義の「隠れた本数が分かる」）と、「すべて閉じる」（派生があるときだけ）。
// 開き閉じを保存できなかったときは、その下に Banner で誤りを出す（pc rules 10.7）
export function ProjectMapSummary({ derivedCount, shownCount, onCollapseAll, branchError }: ProjectMapSummaryProps) {
  return (
    <div className="flex flex-wrap items-center gap-3 border-b border-border px-5 py-3">
      <p className="mr-auto text-caption text-muted-foreground">
        {`派生 ${derivedCount}本 · 表示中 ${shownCount}本 · 帯の太さは階層、青は見終わった部分`}
      </p>
      {derivedCount === 0 ? null : (
        <Button variant="outline" onClick={onCollapseAll}>
          すべて閉じる
        </Button>
      )}
      {branchError === null ? null : (
        <Banner kind="destructive" title={branchError.title} description={branchError.description} className="w-full" />
      )}
    </div>
  );
}
