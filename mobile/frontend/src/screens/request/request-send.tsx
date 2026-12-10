import { useQuery } from "@tanstack/react-query";
import { Button } from "@learning-tree/ui/components/button";
import { CircleCheckIcon } from "@learning-tree/ui/icons/circle-check";
import { requestListQueryOptions } from "../../queries/request";
import { nextQueuePlace } from "../queue/queue-rows";

// 頼む画面の「PCにつながっています」の枠（デザインの「自宅のPCにつながっています」「送ると作成キューのN番目に入ります。」）。
// 作成キューを読めたとき（PC が取り次ぎ役とつながっている）だけ出す。PC の名前は持たないので「自宅の」は付けない
// （人が決めた（2026-12-10、PR #276 の質問で答えた））。読めなければ出さない（PC がつながっていないときは、#77 のとおり送って PC_OFFLINE を示す）
function QueueNote() {
  const queue = useQuery(requestListQueryOptions());
  if (!queue.isSuccess) {
    return null;
  }
  const place = nextQueuePlace(queue.data?.items ?? []);
  return (
    <div className="flex items-start gap-2.5 rounded-xl bg-success-soft px-3.5 py-3 text-body">
      <CircleCheckIcon className="mt-px size-5 shrink-0 text-success" />
      <p>
        <span className="block font-bold">PCにつながっています</span>
        送ると作成キューの{place}番目に入ります。
      </p>
    </div>
  );
}

type RequestSendProps = { pending: boolean; disabled: boolean };

// 頼む画面の下の「PCにつながっています」の枠と「PCに送る」（デザインの並び）
export function RequestSend({ pending, disabled }: RequestSendProps) {
  return (
    <>
      <QueueNote />
      <Button type="submit" pending={pending} disabled={disabled} className="w-full">
        PCに送る
      </Button>
    </>
  );
}
