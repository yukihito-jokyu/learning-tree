import { useSyncExternalStore } from "react";
import { useQuery } from "@tanstack/react-query";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { getClock, subscribeClock, subscribeNothing } from "../../clock";
import { requestListQueryOptions } from "../../queries/request";
import { QueueList } from "./queue-list";
import { queueRows } from "./queue-rows";
import { QueueSheet } from "./queue-sheet";

// スマホアプリのキューの画面（ui.md の「スマホアプリ キューと設定」のキュー、デザインの PhoneRequest2.dc.html のキュー）。
// 最上位の画面なので、題を左に置く。作成中・待ち・失敗の依頼を並べ、行を選ぶと下から出る枠で取り消す・もう一度試す。
// 選んだ依頼は住所の検索の値（requestId）に持つ。開くたびに list_queue で読み直す（ui.md の更新通知）
export function QueueScreen() {
  const { requestId } = useSearch({ from: "/queue/" });
  const navigate = useNavigate({ from: "/queue/" });
  const requests = useQuery(requestListQueryOptions());
  const items = requests.data?.items ?? [];
  // 作成中の依頼があるあいだだけ、始まってからの時間を1秒ごとに数え直す
  const now = useSyncExternalStore(
    items.some((request) => request.state === "running") ? subscribeClock : subscribeNothing,
    getClock,
  );
  const rows = queueRows(items, now);
  // 選んだ依頼が一覧から無くなったら（取り消し済みになったなど）、枠を閉じる
  const selected = rows.find((row) => row.id === requestId);

  return (
    <main className="flex flex-col gap-4 px-5 pt-5 pb-6">
      <h1 className="text-title">キュー</h1>
      <QueueList requests={requests} rows={rows} />
      {selected === undefined ? null : (
        <QueueSheet
          key={selected.id}
          row={selected}
          onClose={() => {
            void navigate({ search: {}, replace: true });
          }}
        />
      )}
    </main>
  );
}
