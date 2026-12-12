import { FcmClient } from "./fcm";
import { logEvent } from "./log";
import type { Notify } from "./schemas/pc";
import type { NotifyAnswer, NotifyPlan, NotifyTarget } from "./store/notify";
import { forgetPushSubscription, planNotifyInTransaction, recordNotifyAnswer } from "./store/notify";

// PC の notify を受けて FCM で送り、notify_result を返す（設計書「知らせを送る（PCから取り次ぎ役へ）」）。
// hub.ts だけが使う。hub.ts を oxlint の max-lines と max-dependencies に収めるため、#83 で op-waits.ts と同じく外に置いた。
// 保管は hub.ts が渡す transact だけで触る（relay の AGENTS.md の「storage を触るのは hub.ts の中だけ」）

// 表の読み書きを1つのトランザクションで行う（hub.ts が ctx.storage.transactionSync で作る）
export type Transact = <T>(fn: (sql: SqlStorage) => T) => T;

const titleByKind = { done: "作成が終わりました", failed: "作成に失敗しました" } as const;
const okMin = 200;
const okMax = 299;

function reply(ws: WebSocket, answer: string): void {
  try {
    ws.send(answer);
  } catch {
    // もう閉じている。sent と skipped は記録したので、PC が送り直せば前の答えを返す。failed は PC が送り直す
  }
}

function logAnswer(answer: NotifyAnswer): void {
  const code = answer.outcome === "failed" ? String(answer.status) : answer.outcome;
  logEvent({ type: "notify_result", id: answer.id, code });
}

// アクセストークンと「送っている id」は Durable Object のメモリに置く（relay の rules 4.1 でフィールドに置いてよいもの）。
// 答えを待つ間は webSocketMessage の Promise が残るので、休止しない
export class Notifier {
  private readonly fcm = new FcmClient();
  // FCM の答えを待っている知らせの id。同じ id の notify がその間にもう1通来たら、送らずに記録して無視する
  private readonly sending = new Set<string>();

  constructor(private readonly transact: Transact) {}

  // 例外を投げない。送れなければ status 0 の failed を返す（設計書の切断後の扱い）
  async notify(ws: WebSocket, message: Notify, env: Env): Promise<void> {
    if (this.sending.has(message.id)) {
      logEvent({ type: "notify", id: message.id, code: "IN_FLIGHT" });
      return;
    }
    const now = Date.now();
    const plan: NotifyPlan = this.transact((sql) => planNotifyInTransaction(sql, env.PC_ID, message, now));
    if ("answer" in plan) {
      reply(ws, plan.answer);
      logEvent({ type: "notify_result", id: message.id });
      return;
    }
    // ここまで await を挟まないので、同じ id の2通目は必ず sending に入った後に来る
    this.sending.add(message.id);
    let answer: NotifyAnswer;
    try {
      answer = await this.deliver(message, plan.send, env);
    } catch {
      // 記録が書けなかったなど。送れたか分からないが、記録していないので failed にする
      answer = { type: "notify_result", id: message.id, outcome: "failed", status: 0 };
    } finally {
      this.sending.delete(message.id);
    }
    reply(ws, JSON.stringify(answer));
    logAnswer(answer);
  }

  // FCM へ送る。sent は PC へ返す前に記録する（答えが PC に届かなくても、送り直しで2回送らない）。
  // トークンが無効なら届け先を消して failed を返す。failed は記録しない
  private async deliver(message: Notify, target: NotifyTarget, env: Env): Promise<NotifyAnswer> {
    const notification = {
      token: target.fcmToken,
      title: titleByKind[message.kind],
      body: message.title,
      kind: message.kind,
      requestId: message.request_id,
    };
    const result = await this.fcm.send(env, notification, Date.now());
    if (result.status >= okMin && result.status <= okMax) {
      const sent = { type: "notify_result", id: message.id, outcome: "sent" } as const;
      this.transact((sql) => recordNotifyAnswer(sql, sent, Date.now()));
      return sent;
    }
    if (result.unregistered) {
      this.transact((sql) => {
        forgetPushSubscription(sql, env.PC_ID, target);
      });
    }
    return { type: "notify_result", id: message.id, outcome: "failed", status: result.status };
  }
}
