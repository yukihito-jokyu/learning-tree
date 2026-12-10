import { useRef, useSyncExternalStore } from "react";
import { useQuery } from "@tanstack/react-query";
import { useNavigate, useRouter, useSearch } from "@tanstack/react-router";
import { getClock, subscribeClock, subscribeNothing } from "../../clock";
import { requestListQueryOptions } from "../../queries/request";
import { QueueList } from "./queue-list";
import { queueRows } from "./queue-rows";
import { QueueSheet } from "./queue-sheet";

// スマホアプリのキューの画面（ui.md の「スマホアプリ キューと設定」のキュー、デザインの PhoneRequest2.dc.html のキュー）。
// 最上位の画面なので、題を左に置く。作成中・待ち・失敗の依頼を並べ、行を選ぶと下から出る枠で取り消す・もう一度試す。
// 選んだ依頼は住所の検索の値（requestId）に持つ。行を選ぶと履歴に積み、Android の戻るでは枠だけを閉じる
// （人が決めた（2026-12-10、PR #276 の質問で答えた））。開くたびに list_queue で読み直す（ui.md の更新通知）
export function QueueScreen() {
  const { requestId } = useSearch({ from: "/queue/" });
  const navigate = useNavigate({ from: "/queue/" });
  const router = useRouter();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const requests = useQuery(requestListQueryOptions());
  const items = requests.data?.items ?? [];
  // 作成中の依頼があるあいだだけ、始まってからの時間を1秒ごとに数え直す
  const now = useSyncExternalStore(
    items.some((request) => request.state === "running") ? subscribeClock : subscribeNothing,
    getClock,
  );
  const rows = queueRows(items, now);
  // 選んだ依頼が一覧から無くなったら（取り消し済みになったなど）undefined。枠は残し、無くなったことを示す
  const selected = rows.find((row) => row.id === requestId);
  // 「閉じる」と、取り消せた・もう一度試せたときは、戻るで枠を開く前の履歴へ戻す（人が決めた（2026-12-10、PR #276 の質問で
  // 答えた））。住所から直に開いて戻る先が無ければ、検索の値を外して置き換える（人が決めた（2026-12-10、寝る前に推奨どおりと
  // 答えた））。送っている間に Android の戻るで枠がもう閉じていたら、今の住所はこの枠のものでないので何もしない
  const close = () => {
    if (router.state.location.search.requestId !== requestId) {
      return;
    }
    if (router.history.canGoBack()) {
      router.history.back();
      return;
    }
    void navigate({ search: {}, replace: true });
  };

  return (
    <main className="flex flex-col gap-4 px-5 pt-5 pb-6">
      {/* 取り消して行が消えたとき、枠を閉じた後のフォーカスの行き先（人が決めた（2026-12-10、PR #276 の質問で答えた）） */}
      <h1 ref={headingRef} tabIndex={-1} className="text-title outline-none">
        キュー
      </h1>
      <QueueList requests={requests} rows={rows} />
      {requestId === undefined ? null : (
        <QueueSheet key={requestId} row={selected} onClose={close} focusAfterClose={headingRef} />
      )}
    </main>
  );
}
