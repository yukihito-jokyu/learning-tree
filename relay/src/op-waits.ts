import type { HubResult } from "./hub";
import { logEvent } from "./log";
import type { OpResult } from "./schemas/pc";

// スマホの操作を PC へ渡し、答えを待つ間の受け口（設計書「スマホの操作を取り次ぐ」の切断後の扱い）。
// hub.ts だけが使う。Durable Object は答えを待つ RPC がある間は休止しないので、クラスのフィールドに置いてよい（relay の rules 4.1）

// PC へ渡すスマホの操作（窓口が形を確かめ、鍵からスマホの ID を引いたもの）
export type OpInput = {
  deviceId: string;
  op: string;
  payload: Record<string, unknown>;
  clientRequestId: string | null;
};

// PC の答え（形を確かめた op_result）。outcome は success（result）・rejected（code と detail）・unauthorized
export type OpAnswer = OpResult;

type Wait = { ws: WebSocket; finish: (result: HubResult<OpAnswer>) => void };

export class OpWaits {
  private readonly waits = new Map<string, Wait>();

  constructor(private readonly timeoutMs: number) {}

  // ws（hello を受けた PC の接続）へ op を送り、同じ id の op_result を timeoutMs まで待つ。
  // 送れなければ PC_OFFLINE、待つ上限を過ぎるか、待つ間に接続が切れたら RESULT_UNKNOWN で終える
  async send(ws: WebSocket, input: OpInput): Promise<HubResult<OpAnswer>> {
    const id = crypto.randomUUID();
    const answer = this.wait(id, ws);
    const message = {
      type: "op",
      id,
      device_id: input.deviceId,
      op: input.op,
      payload: input.payload,
      client_request_id: input.clientRequestId,
    };
    try {
      ws.send(JSON.stringify(message));
    } catch {
      // 送る前に閉じていた。PC へは渡っていない
      this.finish(id, { ok: false, code: "PC_OFFLINE" });
    }
    logEvent({ type: "op", id });
    const result = await answer;
    if (!result.ok) {
      logEvent({ type: "op_result", id, code: result.code });
    }
    return result;
  }

  // PC の答えを、同じ id で待つ受け口に渡す。待つ上限を過ぎてから来た答え（知らない id）は、記録して捨てる
  // （設計書「スマホの操作を取り次ぐ」の切断後の扱い）
  answer(message: OpResult): void {
    if (!this.finish(message.id, { ok: true, value: message })) {
      logEvent({ type: "op_result", id: message.id, code: "UNKNOWN_ID" });
    }
  }

  // ws が閉じた・置き換わったので、その上で待つ全ての受け口を RESULT_UNKNOWN で終える
  endSocket(ws: WebSocket): void {
    for (const [id, wait] of this.waits) {
      if (wait.ws === ws) {
        this.finish(id, { ok: false, code: "RESULT_UNKNOWN" });
      }
    }
  }

  // id の答えを、ws の上で timeoutMs まで待つ。過ぎたら RESULT_UNKNOWN で終える
  private wait(id: string, ws: WebSocket): Promise<HubResult<OpAnswer>> {
    return new Promise((resolve) => {
      const timer = setTimeout(() => {
        this.finish(id, { ok: false, code: "RESULT_UNKNOWN" });
      }, this.timeoutMs);
      this.waits.set(id, {
        ws,
        finish: (result) => {
          clearTimeout(timer);
          resolve(result);
        },
      });
    });
  }

  // id の受け口を外して result で終える。待っていなければ false を返す
  private finish(id: string, result: HubResult<OpAnswer>): boolean {
    const wait = this.waits.get(id);
    if (wait === undefined) {
      return false;
    }
    this.waits.delete(id);
    wait.finish(result);
    return true;
  }
}
