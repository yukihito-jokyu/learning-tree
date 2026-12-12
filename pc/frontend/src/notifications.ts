import type { QueryClient, QueryKey } from "@tanstack/react-query";
import { Events } from "@wailsio/runtime";
import { addNotice } from "./notices";
import { addPairedDevice } from "./paired-devices";

// 中核から画面への知らせ（設計書の「中核から画面への知らせ」）の名前と、受けたら取り直すキー。
// キーは各集約の queries の all（[集約]）にそろえる。名前は中核の notifier.go と同じにする
// queue_changed は、依頼の一覧（作成中の段階・最後の1行と上限の戻る時刻を含む）と、依頼のログと、キューの運転の状態と、公開の一覧を
// 取り直す
const refetchKeys: Record<string, readonly QueryKey[]> = {
  // 公開をやめている run の依頼が取り消しか失敗になると「公開をやめる」を出すので、公開の一覧も取り直す
  queue_changed: [["request"], ["request-log"], ["queue-control"], ["publication"]],
  map_changed: [["video"]],
  // 作成の AI と取り次ぎ役のどちらのつながりが変わっても、同じ名前で届く
  connection_changed: [["agent-connection"], ["relay-connection"]],
  publication_changed: [["publication"]],
  // PC の記録に新しくスマホを加えたら、設定のつないだスマホの一覧を取り直す（下の devicePairedEvent の窓の切り替えと別に受ける）
  device_paired: [["device"]],
  // スマホが自分を外し、PC の記録でも外したら、設定のつないだスマホの一覧を取り直す（人が決めた（2026-12-12、#261 の質問で答えた））
  device_unpaired: [["device"]],
};

// 学習者に読ませる文だけの知らせ。取り直す表示は無く、文を画面の上に出す（notices.ts）
const noticeEvent = "notice";

// PC の記録に新しくスマホを加えた知らせ。一覧の取り直し（refetchKeys）とは別に、「スマホをつなぐ」の窓を変える
// （paired-devices.ts。人が決めた（2026-12-09、PR #254 の質問で答えた））
const devicePairedEvent = "device_paired";

// data の device_id と name を読む。形が違えば空にし、窓を変えない
function pairedDeviceOf(data: unknown): { deviceId: string; name: string } {
  if (
    typeof data === "object" &&
    data !== null &&
    "device_id" in data &&
    typeof data.device_id === "string" &&
    "name" in data &&
    typeof data.name === "string"
  ) {
    return { deviceId: data.device_id, name: data.name };
  }
  return { deviceId: "", name: "" };
}

// data の message を文として読む。形が違えば空にし、出さない
function messageOf(data: unknown): string {
  if (typeof data === "object" && data !== null && "message" in data && typeof data.message === "string") {
    return data.message;
  }
  return "";
}

// 知らせを受けたら、対応する表示を取り直す。同じ知らせが2回届いても、取り直すだけで結果は同じになる。
// notice は文を出す。同じ文が2回届いても1つだけ出す。表に無い名前は受けないので、知らない知らせは無視される。
// 購読はアプリと同じ寿命なので、React の外（main.tsx）で1回だけ呼ぶ。返す関数は購読を外す（テストと開発中の作り直しのため）
export function subscribeNotifications(queryClient: QueryClient): () => void {
  const offs = Object.entries(refetchKeys).map(([name, queryKeys]) =>
    Events.On(name, () => {
      for (const queryKey of queryKeys) {
        void queryClient.invalidateQueries({ queryKey });
      }
    }),
  );
  offs.push(
    Events.On(noticeEvent, (event) => {
      addNotice(messageOf(event.data));
    }),
    Events.On(devicePairedEvent, (event) => {
      const { deviceId, name } = pairedDeviceOf(event.data);
      addPairedDevice(deviceId, name);
    }),
  );
  return () => {
    for (const off of offs) {
      off();
    }
  };
}
