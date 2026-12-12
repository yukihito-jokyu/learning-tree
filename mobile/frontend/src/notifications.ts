import type { QueryClient } from "@tanstack/react-query";
import { Events } from "@wailsio/runtime";
import { requestKeys } from "./queries/request";

// スマホの中核から画面への知らせ（mobile-implement の rules 7.2）。push_received は、作成の結果の知らせが届いた
// （開いている間の onMessageReceived）か、知らせを押した（Android の build/android の PushService・MainActivity）ときに届く
const pushReceivedEvent = "push_received";

// 知らせを受けたら、作成キューの問い合わせを取り直す。同じ知らせが2回届いても、取り直すだけで結果は同じになる。
// 購読はアプリと同じ寿命なので、React の外（main.tsx）で1回だけ呼ぶ（pc rules 10.3）。返す関数は購読を外す（テストのため）
export function subscribeNotifications(queryClient: QueryClient): () => void {
  return Events.On(pushReceivedEvent, () => {
    void queryClient.invalidateQueries({ queryKey: requestKeys.all });
  });
}
