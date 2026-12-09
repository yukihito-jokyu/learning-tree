import { DurableObject } from "cloudflare:workers";

import { logEvent } from "./log";
import { helloSchema, pcMessageSchema, typedMessageSchema } from "./schemas/pc";

// 取り決めの版（設計書の hello の protocol_version。1固定）
const protocolVersion = 1;
// この設計では1通を1MiB以下にする（設計書の最大サイズ）
const maxMessageBytes = 1_048_576;

// 閉じる理由の番号（RFC 6455 の 7.4.1）
const closeReplaced = 1012;
const closePolicyViolation = 1008;
const closeMessageTooBig = 1009;

// ping は Durable Object を起こさずに答える。文字列がぴったり同じときだけ答えるので、PC は空白なしで送る
const pingText = '{"type":"ping"}';
const pongText = '{"type":"pong"}';

// 接続ごとの値。休止で消えないように serializeAttachment に置く
type Attachment = { hello: boolean };

function attachmentOf(ws: WebSocket): Attachment {
  const value: unknown = ws.deserializeAttachment();
  return { hello: typeof value === "object" && value !== null && "hello" in value && value.hello === true };
}

function parseJson(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

function messageText(message: string | ArrayBuffer): string | undefined {
  const bytes = typeof message === "string" ? new TextEncoder().encode(message).byteLength : message.byteLength;
  if (bytes > maxMessageBytes) {
    return undefined;
  }
  return typeof message === "string" ? message : new TextDecoder().decode(message);
}

// PC の Durable Object（pc_id ごとに1つ）。PC との常時の接続を、休止できる WebSocket で保つ
// （設計書「取り次ぎ役との常時の接続（PC）」）
export class PcRelay extends DurableObject<Env> {
  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    this.ctx.setWebSocketAutoResponse(new WebSocketRequestResponsePair(pingText, pongText));
  }

  // 鍵は pc.ts が確かめてから渡す。ここでは受けるだけで、hello はまだ受けていない
  override fetch(): Response {
    const { 0: client, 1: server } = new WebSocketPair();
    this.ctx.acceptWebSocket(server);
    server.serializeAttachment({ hello: false } satisfies Attachment);
    return new Response(null, { status: 101, webSocket: client });
  }

  override webSocketMessage(ws: WebSocket, message: string | ArrayBuffer): void {
    const text = messageText(message);
    if (text === undefined) {
      logEvent({ type: "message_too_big" });
      ws.close(closeMessageTooBig, "message too big");
      return;
    }
    const value = parseJson(text);
    if (!attachmentOf(ws).hello) {
      this.receiveHello(ws, value);
      return;
    }
    const parsed = pcMessageSchema.safeParse(value);
    if (parsed.success) {
      ws.send(pongText);
      return;
    }
    // 未知の type の1通は記録して無視する（設計書の要求の欠落と未知項目）
    const typed = typedMessageSchema.safeParse(value);
    logEvent({ type: typed.success ? typed.data.type : "unknown" });
  }

  override webSocketClose(ws: WebSocket, code: number): void {
    logEvent({ type: "closed", code: String(code) });
    // 閉じる知らせに答えて閉じ終える。もう閉じていれば何もしない
    try {
      ws.close(code, "closed");
    } catch {
      // もう閉じている
    }
  }

  // 検査順は設計書のとおり、hello の形、pc_id の一致、protocol_version の一致の順にする。
  // hello より前のほかの1通と形の違う hello では閉じる
  private receiveHello(ws: WebSocket, value: unknown): void {
    const parsed = helloSchema.safeParse(value);
    if (!parsed.success) {
      logEvent({ type: "hello", code: "INVALID_INPUT" });
      ws.close(closePolicyViolation, "hello required");
      return;
    }
    if (parsed.data.pc_id !== this.env.PC_ID) {
      this.reject(ws, "UNAUTHORIZED");
      return;
    }
    if (parsed.data.protocol_version !== protocolVersion) {
      this.reject(ws, "VERSION_MISMATCH");
      return;
    }
    ws.serializeAttachment({ hello: true } satisfies Attachment);
    // 新しい接続の hello が通ったら、前の接続を 1012（replaced）で閉じる
    for (const other of this.ctx.getWebSockets()) {
      if (other !== ws) {
        other.close(closeReplaced, "replaced");
      }
    }
    // スマホの一覧（表 relay_devices）はつなぐ issue（#75）で作る。それまでは空を返す
    ws.send(JSON.stringify({ type: "hello_ok", devices: [] }));
    logEvent({ type: "hello_ok" });
  }

  private reject(ws: WebSocket, code: "UNAUTHORIZED" | "VERSION_MISMATCH"): void {
    ws.send(JSON.stringify({ type: "rejected", code }));
    logEvent({ type: "rejected", code });
    ws.close(closePolicyViolation, "rejected");
  }
}
