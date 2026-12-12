import type { QueryClient } from "@tanstack/react-query";
import { Events } from "@wailsio/runtime";
import { deviceKeys } from "./queries/device";
import { requestKeys } from "./queries/request";

// スマホの中核から画面への知らせ（mobile-implement の rules 7.2）。push_received は、作成の結果の知らせが届いた
// （開いている間の onMessageReceived）か、知らせを押した（Android の build/android の PushService・MainActivity）ときに届く
const pushReceivedEvent = "push_received";
// notify_changed は、中核が Android から知らせの許可と宛先を受け終えたときに送る（#293。作業役の案（人の確認待ち、#293））
const notifyChangedEvent = "notify_changed";

// 知らせを受けたら、作成キューの問い合わせを取り直す。同じ知らせが2回届いても、取り直すだけで結果は同じになる。
// 購読はアプリと同じ寿命なので、React の外（main.tsx）で1回だけ呼ぶ（pc rules 10.3）。返す関数は購読を外す（テストのため）
// notify_changed を受けたら、設定の「お知らせ」の区画の状態と、つないでいるかを取り直す（起動のときの知らせの登録で鍵を
// 断られると、中核は鍵を消すため。#318）
export function subscribeNotifications(queryClient: QueryClient): () => void {
  const offPushReceived = Events.On(pushReceivedEvent, () => {
    void queryClient.invalidateQueries({ queryKey: requestKeys.all });
  });
  const offNotifyChanged = Events.On(notifyChangedEvent, () => {
    void queryClient.invalidateQueries({ queryKey: deviceKeys.all });
  });
  return () => {
    offPushReceived();
    offNotifyChanged();
  };
}
