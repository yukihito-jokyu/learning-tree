import { DurableObject } from "cloudflare:workers";

import type { ErrorCode } from "./http";
import { messageText, parseJson } from "./http";
import { logEvent } from "./log";
import { migrate } from "./migrations";
import { Notifier } from "./notify";
import type { OpAnswer, OpInput } from "./op-waits";
import { OpWaits } from "./op-waits";
import type { Attachment, IssueCode, PcMessage } from "./schemas/pc";
import { attachmentSchema, helloSchema, issueCodeIdSchema, pcMessageSchema, typedMessageSchema } from "./schemas/pc";
import type { PutMapRequest } from "./schemas/pc-publish";
import {
  deviceSummaries,
  issueCodeInTransaction,
  pairedDeviceId,
  pairInTransaction,
  revokeDevice,
  revokeSelf,
  savePush,
} from "./store/pairing";
import type { PushRequest } from "./store/pairing";
import type { PassphraseAttemptInput, PublicMapSummaryRow, ViewerMap } from "./store/publish";
import {
  deleteMapInTransaction,
  findViewerImage,
  findViewerMap,
  listPublicMap,
  recordPassphraseAttemptInTransaction,
  putImage,
  putMapInTransaction,
  staleMapRevision,
} from "./store/publish";

// 取り決めの版（設計書の hello の protocol_version。1固定）
const protocolVersion = 1;
// スマホの操作を PC へ渡してから op_result を待つ上限（設計書「スマホの操作を取り次ぐ」の切断後の扱い。15秒）
const opTimeoutMs = 15_000;

// 閉じる理由の番号（RFC 6455 の 7.4.1）
const closeReplaced = 1012;
const closePolicyViolation = 1008;
const closeMessageTooBig = 1009;
// 受けた時の鍵が今の鍵と違う接続を閉じる番号。鍵が通らなくなった接続なので、方針に反するときの 1008（policy violation）にする。
// PC は 1012 だけを replaced として60秒待つので、それ以外の番号で閉じれば1秒からつなぎ直し、古い鍵の 401 を受けて relay_next に移る
const closeKeyChanged = 1008;
// 古い鍵の接続を見直す間隔（30秒）。配備では休止した WebSocket が切れず、ping も Durable Object を起こさないので、alarm で見直す（#67）
const keyCheckIntervalMs = 30_000;
// 接続を受けてから hello を待つ上限（30秒）。hello を送らない接続が残ると alarm が鳴り続けるので、これを過ぎたら alarm で
// 1008 で閉じる（PR #286 の見直し、#67）。PC の handshakeTimeout（10秒）より長くし、hello を送る PC は閉じない
const helloTimeoutMs = 30_000;

// pc.ts が確かめた PC の鍵のハッシュを Durable Object へ渡す内部の見出し。pc.ts が必ず上書きするので、PC が同じ名前で
// 送ってきても信じてよい。Durable Object の env ではなく、これを添え書きに残すのは、配備の直後に Worker と Durable Object が
// 違う版で動いても、古い鍵で通った接続を alarm で閉じるため（PR #286 の見直し）
export const verifiedKeyHashHeader = "X-Relay-Verified-Key-Hash";

// ping は Durable Object を起こさずに答える。文字列がぴったり同じときだけ答えるので、PC は空白なしで送る
const pingText = '{"type":"ping"}';
const pongText = '{"type":"pong"}';

// つなぐ要求（窓口が形を確かめ、スマホの鍵のハッシュを作ったもの）
export type PairInput = { code: string; name: string; tokenHash: string };

// 窓口が一覧の行・見る人の公開の情報の型を store/ から直に import しないよう、ここから書き出す
export type { PublicMapSummaryRow, ViewerMap };

// 窓口から呼ぶメソッドの答え。RPC を越えると例外の型が消えるので、例外を投げずに返す
// STALE のときは、置いてある公開の情報の revision を revision に入れる（PC がその次の版で置き直すため）
export type HubResult<T> = { ok: true; value: T } | { ok: false; code: ErrorCode; field?: string; revision?: number };

// 接続ごとの値（schemas/pc.ts の attachmentSchema）。休止で消えないように serializeAttachment に置く。
// 形の合わない値は、hello も鍵も無い接続として扱う
function attachmentOf(ws: WebSocket): Attachment {
  const parsed = attachmentSchema.safeParse(ws.deserializeAttachment());
  return parsed.success ? parsed.data : { hello: false };
}

// hello を受けず、受けてから hello を待つ上限を過ぎた接続か。
// 受けた時刻の無い接続（直しの前に受けたもの）は、いつ受けたか分からず、残すと alarm が鳴り続けるので、過ぎたものとして扱う
function helloExpired(attachment: Attachment, now: number): boolean {
  return !attachment.hello && now - (attachment.acceptedAt ?? 0) >= helloTimeoutMs;
}

// PC の Durable Object（pc_id ごとに1つ）。PC との常時の接続を、休止できる WebSocket で保つ
// （設計書「取り次ぎ役との常時の接続（PC）」）
export class PcRelay extends DurableObject<Env> {
  // 答えを待っているスマホの操作（relay の rules 4.1 でフィールドに置いてよいもの）
  private readonly opWaits = new OpWaits(opTimeoutMs);
  // 知らせ（notify.ts）。FCM のアクセストークンと、FCM の答えを待っている知らせの id を持つ
  private readonly notifier = new Notifier((fn) => this.ctx.storage.transactionSync(() => fn(this.ctx.storage.sql)));

  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    void ctx.blockConcurrencyWhile(() => {
      migrate(ctx.storage);
      return Promise.resolve();
    });
    this.ctx.setWebSocketAutoResponse(new WebSocketRequestResponsePair(pingText, pongText));
  }

  // 鍵は pc.ts が確かめてから渡す。ここでは受けるだけで、hello はまだ受けていない。
  // pc.ts が確かめた鍵のハッシュと受けた時刻を残し、alarm が無ければ30秒後に置く（鍵が変わった接続と、hello の無いまま
  // 上限を過ぎた接続を alarm で閉じるため）
  override async fetch(request: Request): Promise<Response> {
    const { 0: client, 1: server } = new WebSocketPair();
    this.ctx.acceptWebSocket(server);
    // 見出しが無ければ、どの鍵で通ったか分からないので、鍵の無い接続として alarm で閉じる側に倒す
    const keyHash = request.headers.get(verifiedKeyHashHeader) ?? undefined;
    server.serializeAttachment({ hello: false, keyHash, acceptedAt: Date.now() } satisfies Attachment);
    if ((await this.ctx.storage.getAlarm()) === null) {
      await this.ctx.storage.setAlarm(Date.now() + keyCheckIntervalMs);
    }
    return new Response(null, { status: 101, webSocket: client });
  }

  // 受けた時の鍵が今の鍵と違う接続と、鍵を残していない接続（#67 の直しの前に受けたもの）を閉じる。
  // --rekey の配備の後も古い鍵の接続が切れなかったため（本物の Cloudflare で確かめた。#67）。
  // hello の無いまま受けてから30秒を過ぎた接続も閉じる（hello を送らない接続が残ると alarm が鳴り続けるため）。
  // 残った接続があれば、30秒後にもう一度見直す
  override async alarm(): Promise<void> {
    let kept = 0;
    for (const ws of this.ctx.getWebSockets()) {
      const attachment = attachmentOf(ws);
      if (attachment.keyHash !== this.env.PC_KEY_SHA256) {
        this.closeByAlarm(ws, closeKeyChanged, "key changed", "key_changed");
      } else if (helloExpired(attachment, Date.now())) {
        this.closeByAlarm(ws, closePolicyViolation, "hello timeout", "hello_timeout");
      } else {
        kept += 1;
      }
    }
    if (kept > 0) {
      await this.ctx.storage.setAlarm(Date.now() + keyCheckIntervalMs);
    }
  }

  // alarm で閉じる接続を閉じ、ログの type で理由（鍵が変わった・hello の無いまま上限を過ぎた）を分ける
  private closeByAlarm(ws: WebSocket, code: number, reason: string, type: string): void {
    this.opWaits.endSocket(ws);
    try {
      ws.close(code, reason);
    } catch {
      // もう閉じている
    }
    logEvent({ type, code: String(code) });
  }

  // notify は FCM の答えを待つので Promise を返す（待つ間に来たほかの1通も受ける）
  override webSocketMessage(ws: WebSocket, message: string | ArrayBuffer): Promise<void> | undefined {
    const text = messageText(message);
    if (text === undefined) {
      logEvent({ type: "message_too_big" });
      ws.close(closeMessageTooBig, "message too big");
      return undefined;
    }
    const value = parseJson(text);
    if (!attachmentOf(ws).hello) {
      this.receiveHello(ws, value);
      return undefined;
    }
    const parsed = pcMessageSchema.safeParse(value);
    if (!parsed.success) {
      // 未知の type の1通は記録して無視する（設計書「取り次ぎ役との常時の接続（PC）」の要求の欠落と未知項目）
      const typed = typedMessageSchema.safeParse(value);
      if (typed.success && typed.data.type === "issue_code") {
        this.rejectIssueCode(ws, value);
        return undefined;
      }
      logEvent({ type: typed.success ? typed.data.type : "unknown" });
      return undefined;
    }
    return this.receive(ws, parsed.data);
  }

  // hello の後に受けた形の合う1通を、type ごとに処理する（webSocketMessage を oxlint の complexity 10 に収めるため分けた）
  private receive(ws: WebSocket, message: PcMessage): Promise<void> | undefined {
    switch (message.type) {
      case "ping": {
        ws.send(pongText);
        break;
      }
      case "issue_code": {
        this.issueCode(ws, message, Date.now());
        break;
      }
      case "revoke_device": {
        ws.send(revokeDevice(this.ctx.storage.sql, this.env.PC_ID, message));
        logEvent({ type: "device_revoked", id: message.id });
        break;
      }
      case "op_result": {
        this.opWaits.answer(message);
        break;
      }
      case "notify": {
        return this.notifier.notify(ws, message, this.env);
      }
    }
    return undefined;
  }

  // スマホの鍵のハッシュが、この PC の paired のスマホのものなら、そのスマホの ID を返す（外した revoked の鍵は使えない）
  pairedDeviceId(tokenHash: string): string | null {
    return pairedDeviceId(this.ctx.storage.sql, this.env.PC_ID, tokenHash);
  }

  // 知らせの受け取りを登録する（設計書「知らせの受け取りを登録する」）。形とトークンの形は窓口が確かめた。この PC の paired の
  // スマホの行だけを書き換え、窓口が鍵を確かめた後に外されていて書き換える行が無ければ UNAUTHORIZED を返す。
  // 同じ内容を2回送っても、行と答えは同じになる
  registerPush(deviceId: string, input: PushRequest): HubResult<Record<string, never>> {
    return savePush(this.ctx.storage.sql, this.env.PC_ID, deviceId, input);
  }

  // PC が hello を済ませてつながっているか（設計書「スマホの操作を取り次ぐ」の検査順の2つ目）
  isPcConnected(): boolean {
    return this.helloedSocket() !== undefined;
  }

  // スマホの操作を PC へ op で渡し、同じ id の op_result を待つ（設計書「スマホの操作がPCへ届き答えが返る順序」）。
  // PC がつながっていなければ PC_OFFLINE、15秒までに答えが無いか、待つ間に接続が切れたら RESULT_UNKNOWN を返す。
  // unpair_self に PC が success で答えたら、取り次ぎ役でもそのスマホを外す（store/pairing.ts の revokeSelf）
  async sendOp(input: OpInput): Promise<HubResult<OpAnswer>> {
    const ws = this.helloedSocket();
    if (ws === undefined) {
      return { ok: false, code: "PC_OFFLINE" };
    }
    const result = await this.opWaits.send(ws, input);
    revokeSelf(this.ctx.storage.sql, this.env.PC_ID, input, result);
    return result;
  }

  // hello を受けた接続（新しい接続の hello が通ると前の接続を閉じるので、多くて1つ）
  private helloedSocket(): WebSocket | undefined {
    return this.ctx.getWebSockets().find((ws) => attachmentOf(ws).hello);
  }

  // スマホをつなぐ（設計書「コードでスマホをつなぐ」）。形と6けたは窓口が確かめ、鍵の乱数とハッシュも窓口が先に作った。
  // 検査と書き込みは1つのトランザクションで行う（同じコードを2台が同時に送っても1台だけがつなげる）。
  // 確定の後に、hello を受けた接続へ paired を送る
  pair(input: PairInput, now: number): HubResult<{ device_id: string }> {
    const deviceId = crypto.randomUUID();
    const { sql } = this.ctx.storage;
    const device = { code: input.code, pcId: this.env.PC_ID, deviceId, tokenHash: input.tokenHash, name: input.name };
    const result = this.ctx.storage.transactionSync(() => pairInTransaction(sql, device, now));
    if (!result.ok) {
      logEvent({ type: "pair", code: result.code });
      return result;
    }
    this.sendPaired(JSON.stringify({ type: "paired", device_id: deviceId, name: input.name, paired_at: now }));
    logEvent({ type: "paired" });
    return { ok: true, value: { device_id: deviceId } };
  }

  // 送れなくても、つないだことは確定している。PC は次の hello_ok の一覧で加える（設計書「スマホとPCをつなぐ・外す」）
  private sendPaired(text: string): void {
    for (const ws of this.ctx.getWebSockets()) {
      if (attachmentOf(ws).hello) {
        try {
          ws.send(text);
        } catch {
          // もう閉じている
        }
      }
    }
  }

  override webSocketClose(ws: WebSocket, code: number): void {
    logEvent({ type: "closed", code: String(code) });
    this.opWaits.endSocket(ws);
    // 閉じる知らせに答えて閉じ終える。もう閉じていれば何もしない
    try {
      ws.close(code, "closed");
    } catch {
      // もう閉じている
    }
  }

  // 置いてある公開の情報より古い revision なら、置いてある revision を返す（設計書「公開の情報を置く・消す」の検査順の revision の大小）
  staleRevision(slug: string, revision: number): number | undefined {
    return staleMapRevision(this.ctx.storage.sql, slug, revision);
  }

  // 公開の情報の全体を置き換える（store/publish.ts の putMapInTransaction）
  putMap(slug: string, input: PutMapRequest, now: number): HubResult<{ revision: number }> {
    const { sql } = this.ctx.storage;
    const put = { slug, pcId: this.env.PC_ID, request: input, now };
    return this.ctx.storage.transactionSync(() => putMapInTransaction(sql, put));
  }

  // 公開の情報と slug の画像を全て消す（store/publish.ts の deleteMapInTransaction）
  deleteMap(slug: string, revision: number): HubResult<Record<string, never>> {
    const { sql } = this.ctx.storage;
    return this.ctx.storage.transactionSync(() => deleteMapInTransaction(sql, slug, revision));
  }

  // 画像を1枚置く。同じハッシュの再送も成功にする（本体とハッシュが合うことは窓口が確かめた）
  putImage(slug: string, imageHash: string, bytes: ArrayBuffer, now: number): HubResult<{ image_hash: string }> {
    putImage(this.ctx.storage.sql, { slug, imageHash, bytes, now });
    return { ok: true, value: { image_hash: imageHash } };
  }

  // 公開中のプロジェクトの一覧（設計書「公開中のプロジェクトの一覧を取る」）。誰でも見られるものだけを載せる。
  // 置いた map_json を読めなければ FAILED を返す
  listPublicProjects(): HubResult<PublicMapSummaryRow[]> {
    try {
      return { ok: true, value: listPublicMap(this.ctx.storage.sql) };
    } catch {
      return { ok: false, code: "FAILED" };
    }
  }

  // 見る人の向けの公開の情報（設計書「マップの情報を取る」）。無ければ NOT_FOUND、置いた値を読めなければ FAILED を返す
  findViewerMap(slug: string, clientKey: string, now: number): HubResult<ViewerMap> {
    try {
      const map = findViewerMap(this.ctx.storage.sql, slug, clientKey, now);
      return map === undefined ? { ok: false, code: "NOT_FOUND" } : { ok: true, value: map };
    } catch {
      return { ok: false, code: "FAILED" };
    }
  }

  // 合言葉の照合の結果を記録する（store/publish.ts の recordPassphraseAttemptInTransaction）。通すなら今のマップ、間違いなら
  // WRONG_PASSPHRASE、止めているなら RATE_LIMITED、公開をやめたなら NOT_FOUND、記録できなければ FAILED を返す
  recordPassphraseAttempt(input: PassphraseAttemptInput): HubResult<{ mapJson: string }> {
    const { sql } = this.ctx.storage;
    try {
      const verdict = this.ctx.storage.transactionSync(() => recordPassphraseAttemptInTransaction(sql, input));
      return verdict.matched ? { ok: true, value: { mapJson: verdict.mapJson } } : { ok: false, code: verdict.code };
    } catch {
      return { ok: false, code: "FAILED" };
    }
  }

  // 公開ページの画像の本体（設計書「公開ページの画像を取る」）。無いか今のマップが指さなければ NOT_FOUND、読めなければ FAILED
  findImage(slug: string, imageHash: string): HubResult<ArrayBuffer> {
    try {
      const bytes = findViewerImage(this.ctx.storage.sql, slug, imageHash);
      return bytes === undefined ? { ok: false, code: "NOT_FOUND" } : { ok: true, value: bytes };
    } catch {
      return { ok: false, code: "FAILED" };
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
    ws.serializeAttachment({ ...attachmentOf(ws), hello: true } satisfies Attachment);
    // 新しい接続の hello が通ったら、前の接続を 1012（replaced）で閉じる
    for (const other of this.ctx.getWebSockets()) {
      if (other !== ws) {
        this.opWaits.endSocket(other);
        other.close(closeReplaced, "replaced");
      }
    }
    // この PC の表 relay_devices の全ての行（paired と revoked）を返す
    const devices = deviceSummaries(this.ctx.storage.sql, this.env.PC_ID);
    ws.send(JSON.stringify({ type: "hello_ok", devices }));
    logEvent({ type: "hello_ok" });
  }

  // つなぎ込みのコードを作る（設計書「つなぎ込みのコードを作る」）。検査順の1つ目（PC の認証済みの接続か）は、
  // hello を受けた接続だけがここに来ることで満たす。2つ目（paired のスマホが5台より少ないか）に通らなければ、
  // 何も書かずに DEVICE_LIMIT を返す。期限から1日過ぎた行を消し、前の有効なコードを無効にして、どの行とも重ならない新しいコードを作る
  private issueCode(ws: WebSocket, message: IssueCode, now: number): void {
    const { sql } = this.ctx.storage;
    const issued = this.ctx.storage.transactionSync(() => issueCodeInTransaction(sql, this.env.PC_ID, now));
    if (issued === undefined) {
      ws.send(JSON.stringify({ type: "issue_code_result", id: message.id, code: "DEVICE_LIMIT" }));
      logEvent({ type: "issue_code_result", id: message.id, code: "DEVICE_LIMIT" });
      return;
    }
    const { code, expiresAt } = issued;
    ws.send(JSON.stringify({ type: "issue_code_result", id: message.id, code, expires_at: expiresAt }));
    logEvent({ type: "issue_code_result", id: message.id });
  }

  // 形の違う issue_code は、id が読めるときは同じ id で INVALID_INPUT を返し、読めなければ記録だけにする。
  // どちらも接続は閉じない（人が決めた（2026-12-09、PR #251 の質問で答えた））。ログの項目（type と code）は人が決めた（2026-12-09、PR #251 の質問で答えた）
  private rejectIssueCode(ws: WebSocket, value: unknown): void {
    logEvent({ type: "issue_code", code: "INVALID_INPUT" });
    const readable = issueCodeIdSchema.safeParse(value);
    if (readable.success) {
      ws.send(JSON.stringify({ type: "issue_code_result", id: readable.data.id, code: "INVALID_INPUT" }));
    }
  }

  private reject(ws: WebSocket, code: "UNAUTHORIZED" | "VERSION_MISMATCH"): void {
    ws.send(JSON.stringify({ type: "rejected", code }));
    logEvent({ type: "rejected", code });
    ws.close(closePolicyViolation, "rejected");
  }
}
