import { useSyncExternalStore } from "react";
import { dismissNotice, getNotices, subscribeNotices } from "../../notices";

// 中核から届いた知らせの文と、閉じる操作。部品はこの答えを見せるだけ
export function useNotices() {
  const notices = useSyncExternalStore(subscribeNotices, getNotices);
  return { notices, dismiss: dismissNotice };
}
