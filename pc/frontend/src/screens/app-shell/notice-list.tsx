import { Banner } from "@learning-tree/ui/components/banner";
import { Button } from "@learning-tree/ui/components/button";
import { useNotices } from "./use-notices";

// 中核から届いた知らせ（notice）を、右の領域の上に注意の Banner で並べる。どの画面にいても見え、閉じるまで残す
export function NoticeList() {
  const { notices, dismiss } = useNotices();
  if (notices.length === 0) {
    return null;
  }
  return (
    <ul aria-label="アプリからの知らせ" className="flex flex-col gap-3 px-8 pt-8">
      {notices.map((message) => (
        <li key={message} className="flex items-start gap-3">
          <Banner kind="warning" title="アプリからの知らせ" description={message} className="grow" />
          <Button
            variant="outline"
            onClick={() => {
              dismiss(message);
            }}
          >
            閉じる
          </Button>
        </li>
      ))}
    </ul>
  );
}
