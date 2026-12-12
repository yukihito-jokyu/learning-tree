import { z } from "zod";

import type { Notify } from "../schemas/pc";
import { findDeviceOfPc, updateDevicePushSubscription } from "./devices";
import type { DeviceRow } from "./devices";
import { deleteSentNotification, findSentNotification, insertSentNotification } from "./sent-notifications";

// 知らせを送るか決めて、送った記録を残す（設計書「知らせを送る（PCから取り次ぎ役へ）」）。表をまたぐので store/ に置き、
// 呼ぶのは notify.ts だけ。hub.ts を oxlint の max-lines に収めるため、#83 で hub.ts の外に置いた

// 同じ id の知らせを送らずに前の答えを返す長さと、記録を残す長さ（7日。設計書の再送・重複と data.md の relay_sent_notifications）
const sentRetentionMs = 604_800_000;

export type SkipReason = "revoked" | "disabled" | "no_subscription";

// PC へ返す notify_result（設計書の応答の種類。sent・skipped（reason）・failed（status））
export type NotifyAnswer =
  | { type: "notify_result"; id: string; outcome: "sent" }
  | { type: "notify_result"; id: string; outcome: "skipped"; reason: SkipReason }
  | { type: "notify_result"; id: string; outcome: "failed"; status: number };

// 届け先の JSON（data.md の relay_devices の push_subscription_json。{"fcm_token": <トークン>}）
const pushSubscriptionSchema = z.object({ fcm_token: z.string().min(1) });

function fcmTokenOf(json: string | null): string | undefined {
  if (json === null) {
    return undefined;
  }
  try {
    const parsed = pushSubscriptionSchema.safeParse(JSON.parse(json));
    return parsed.success ? parsed.data.fcm_token : undefined;
  } catch {
    return undefined;
  }
}

// FCM へ送る届け先。pushSubscriptionJson は、トークンが無効のときに同じ届け先だけを消すために持つ
export type NotifyTarget = { deviceId: string; fcmToken: string; pushSubscriptionJson: string };

// 設計書の検査順（paired か、その種類が有効か、届け先があるか）で、送らない理由か届け先を返す。
// relay_devices に無い device_id（ほかの PC のスマホを含む）は、外したものと同じく revoked にする（作業役の案、#83）
function checkDevice(device: DeviceRow | undefined, kind: Notify["kind"]): SkipReason | NotifyTarget {
  if (device?.state !== "paired") {
    return "revoked";
  }
  if ((kind === "done" ? device.notify_done : device.notify_failed) !== 1) {
    return "disabled";
  }
  const json = device.push_subscription_json;
  const fcmToken = fcmTokenOf(json);
  if (json === null || fcmToken === undefined) {
    return "no_subscription";
  }
  return { deviceId: device.device_id, fcmToken, pushSubscriptionJson: json };
}

// 送らずに返す答え（JSON）か、FCM へ送る届け先
export type NotifyPlan = { answer: string } | { send: NotifyTarget };

// 答えを記録して、その JSON を返す。加えるたびに7日より古い行を消す。トランザクションの中で呼ぶ
export function recordNotifyAnswer(sql: SqlStorage, answer: NotifyAnswer, now: number): string {
  const outcome = JSON.stringify(answer);
  deleteSentNotification(sql, now - sentRetentionMs);
  insertSentNotification(sql, { id: answer.id, outcome, at: now });
  return outcome;
}

// 7日以内に同じ id へ答えていれば前の答えを、送らない理由があれば skipped を記録して返す。どちらでもなければ届け先を返す。
// トランザクションの中で呼ぶ
export function planNotifyInTransaction(sql: SqlStorage, pcId: string, message: Notify, now: number): NotifyPlan {
  const previous = findSentNotification(sql, message.id, now - sentRetentionMs);
  if (previous !== undefined) {
    return { answer: previous.outcome };
  }
  const checked = checkDevice(findDeviceOfPc(sql, pcId, message.device_id), message.kind);
  if (typeof checked === "string") {
    return {
      answer: recordNotifyAnswer(
        sql,
        { type: "notify_result", id: message.id, outcome: "skipped", reason: checked },
        now,
      ),
    };
  }
  return { send: checked };
}

// FCM がトークンを無効と答えたので、送った時の届け先を消す（store/devices.ts の updateDevicePushSubscription）
export function forgetPushSubscription(sql: SqlStorage, pcId: string, send: NotifyTarget): void {
  updateDevicePushSubscription(sql, pcId, send.deviceId, send.pushSubscriptionJson);
}
