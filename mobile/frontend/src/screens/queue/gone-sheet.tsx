import type { RefObject } from "react";
import { Banner } from "@learning-tree/ui/components/banner";
import { BottomSheet } from "@learning-tree/ui/components/bottom-sheet";
import { Button } from "@learning-tree/ui/components/button";
import type { ErrorText } from "../../error-messages";
import type { QueueRow } from "./queue-rows";

type GoneSheetProps = {
  // 最後に見えた行
  row: QueueRow;
  // 押した後に断られたときの文。無ければ、無くなったことを示す
  failure: ErrorText | null;
  onClose: () => void;
  focusAfterClose: RefObject<HTMLElement | null>;
};

// 開いている依頼が作成キューの一覧から無くなったとき（PC で完了・取り消し済みになった、依頼が無くなった）の文
const goneText: ErrorText = {
  title: "この依頼は作成キューの一覧から無くなりました。",
  description: "PCで完了したか、取り消されました。",
};

// 開いている依頼が一覧から無くなったときの枠。押す前でも押した後でも、枠を残して帯と「閉じる」だけを出し、通らない操作の
// ボタンと今と違う札は出さない（人が決めた（2026-12-10、寝る前に推奨どおりと答えた））
export function GoneSheet({ row, failure, onClose, focusAfterClose }: GoneSheetProps) {
  const text = failure ?? goneText;
  return (
    <BottomSheet open title={row.title} onClose={onClose} focusAfterClose={focusAfterClose}>
      <p className="text-caption text-muted-foreground">{row.detail}</p>
      <Banner kind="destructive" title={text.title} description={text.description} />
      <Button variant="outline" onClick={onClose} className="mt-1.5 w-full">
        閉じる
      </Button>
    </BottomSheet>
  );
}
