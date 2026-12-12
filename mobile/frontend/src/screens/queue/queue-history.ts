import type { RouterHistory } from "@tanstack/react-router";

// 知らせを押してアプリを起こしたとき、画面は依頼の枠の住所（/queue?requestId=…。Android の PushSetup.queueFragment）から
// 始まり、それが履歴の最初の項目になる。そのままだと Android の戻るでアプリが閉じるので、起動の1回だけ、その下に
// キューの一覧（/queue）を積む（#298）。開いている間に押したとき（onNewIntent が location.hash を変える）と、ふだんの
// 画面の移動では呼ばない
export function needsQueueBelow(path: string, search: string, firstEntry: boolean): boolean {
  return firstEntry && path === "/queue" && new URLSearchParams(search).get("requestId") !== null;
}

// 起動したときに1回だけ、ルーターを作る前に呼ぶ。firstEntry は、この項目にまだ履歴の状態が無い（文書を読み込んだ直後の
// 最初の項目）か。TanStack の history は書き込みを次の microtask にまとめるので、置き換えと積むのを別々に書き出す
export function stackQueueBelowSheet(history: RouterHistory, firstEntry: boolean): void {
  const { pathname, search, href } = history.location;
  if (!needsQueueBelow(pathname, search, firstEntry)) {
    return;
  }
  history.replace("/queue");
  history.flush();
  history.push(href);
  history.flush();
}
