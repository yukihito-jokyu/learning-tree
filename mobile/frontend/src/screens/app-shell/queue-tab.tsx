import { useQuery } from "@tanstack/react-query";
import { ClockIcon } from "@learning-tree/ui/icons/clock";
import { requestListQueryOptions } from "../../queries/request";
import { hasFailedRequest } from "../queue/queue-rows";
import { TabLink } from "./tab-link";

// 下のタブの「キュー」。失敗した依頼があれば、デザインどおり印の点を付け、読み上げでも分かるよう「失敗した依頼あり」を添える
// （ui.md の「失敗した依頼があれば印を付ける」）。タブのためには読まず、キューの画面や頼む画面が読んだ作成キューの答えを見る
// （作業役の案（人の確認待ち、#79））
export function QueueTab() {
  const requests = useQuery({ ...requestListQueryOptions(), enabled: false });
  const failed = hasFailedRequest(requests.data?.items ?? []);
  return (
    <TabLink to="/queue" icon={<ClockIcon />} className="relative">
      キュー
      {failed ? (
        <>
          <span aria-hidden="true" className="absolute top-2 left-[calc(50%+8px)] size-2 rounded-sm bg-primary" />
          <span className="sr-only">失敗した依頼あり</span>
        </>
      ) : null}
    </TabLink>
  );
}
