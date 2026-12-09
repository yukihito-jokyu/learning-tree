import { DurableObject } from "cloudflare:workers";

import type { ErrorCode } from "./http";
import { logEvent } from "./log";
import { migrations } from "./migrations";
import type { PairRequest } from "./schemas/api";
import type { IssueCode } from "./schemas/pc";
import { helloSchema, issueCodeIdSchema, pcMessageSchema, typedMessageSchema } from "./schemas/pc";
import type { PublicMap, PutMapRequest } from "./schemas/pc-publish";
import { findDevice, insertDevice, listDevice } from "./store/devices";
import {
  deletePairingCode,
  findPairingCode,
  insertPairingCode,
  updatePairingCode,
  updatePairingCodeFailedAttempts,
  updatePairingCodeState,
} from "./store/pairing-codes";
import { deletePublicImage, insertPublicImage, listPublicImage } from "./store/public-images";
import { deletePublicMap, findPublicMap, insertPublicMap } from "./store/public-maps";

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

// つなぎ込みのコードの期限（作った時刻 + 10分）と、期限の後に行を残す長さ（1日）（設計書の表 relay_pairing_codes）
const pairingCodeLifetimeMs = 600_000;
const pairingCodeRetentionMs = 86_400_000;
// コードは 000000〜999999 の6けた
const pairingCodeSpace = 1_000_000;
const pairingCodeDigits = 6;
// 32ビットの乱数のうち、pairingCodeSpace の倍数に収まる範囲。超えた値を引き直して、数字ごとの偏りをなくす
const uint32Range = 0x1_00_00_00_00;
const pairingCodeAcceptBelow = Math.floor(uint32Range / pairingCodeSpace) * pairingCodeSpace;
// paired のスマホは5台まで、コードは5回間違えると無効にする（設計書「スマホとPCをつなぐ・外す」）
const maxPairedDevices = 5;
const maxFailedAttempts = 5;
// スマホの鍵は256ビットの乱数の base64url（設計書「コードでスマホをつなぐ」の device_token）。表には SHA-256 の小文字16進だけを置く
const deviceTokenBytes = 32;
const hexRadix = 16;
const hexDigitsPerByte = 2;

// 窓口から呼ぶメソッドの答え。RPC を越えると例外の型が消えるので、例外を投げずに返す
export type HubResult<T> = { ok: true; value: T } | { ok: false; code: ErrorCode; field?: string };

// つないだスマホへ1度だけ返す答え（設計書「コードでスマホをつなぐ」の paired）
export type PairResult = { device_id: string; device_token: string };

// 窓口から呼ぶメソッドの答え。RPC を越えると例外の型が消えるので、例外を投げずに返す
// STALE のときは、置いてある公開の情報の revision を revision に入れる（PC がその次の版で置き直すため）
export type HubResult<T> = { ok: true; value: T } | { ok: false; code: ErrorCode; field?: string; revision?: number };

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

function randomPairingCode(): string {
  const buffer = new Uint32Array(1);
  for (;;) {
    crypto.getRandomValues(buffer);
    const [value] = buffer;
    if (value !== undefined && value < pairingCodeAcceptBelow) {
      return String(value % pairingCodeSpace).padStart(pairingCodeDigits, "0");
    }
  }
}

// 鍵は詰め物なしの base64url（32バイトで43文字）
async function newDeviceToken(): Promise<{ token: string; tokenHash: string }> {
  const bytes = crypto.getRandomValues(new Uint8Array(deviceTokenBytes));
  const token = btoa(String.fromCodePoint(...bytes))
    .replaceAll("+", "-")
    .replaceAll("/", "_")
    .replaceAll("=", "");
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(token));
  const tokenHash = [...new Uint8Array(digest)]
    .map((byte) => byte.toString(hexRadix).padStart(hexDigitsPerByte, "0"))
    .join("");
  return { token, tokenHash };
}

function pairedDeviceCount(sql: SqlStorage, pcId: string): number {
  return listDevice(sql, pcId).filter((device) => device.state === "paired").length;
}

type DeviceInput = { code: string; pcId: string; deviceId: string; tokenHash: string; name: string };

// コードの有無と状態・期限・台数を検査順に見て、通れば使用済みにしてスマホの行を加える。トランザクションの中で呼ぶ。
// 送られたコードがこの PC の active でなければ（無い・used・invalid）、この PC の active で期限前のコードの間違いを1増やし、
// 5回で無効にする。active で期限切れのコードは無効にするが、間違いには数えない。DEVICE_LIMIT は記録を変えない
// （主キーが (code, pc_id) なので、違う数字はどの行にも当たらない。設計書 C044 に合わせた数え方。人が決めた（2026-12-09、PR #254 の質問で答えた））
function pairInTransaction(sql: SqlStorage, device: DeviceInput, now: number): HubResult<null> {
  const row = findPairingCode(sql, device.code, device.pcId);
  if (row?.state !== "active") {
    updatePairingCodeFailedAttempts(sql, device.pcId, now, maxFailedAttempts);
    return { ok: false, code: "CODE_INVALID" };
  }
  if (now >= row.expires_at) {
    updatePairingCodeState(sql, device.code, device.pcId, "invalid");
    return { ok: false, code: "CODE_INVALID" };
  }
  if (pairedDeviceCount(sql, device.pcId) >= maxPairedDevices) {
    return { ok: false, code: "DEVICE_LIMIT" };
  }
  updatePairingCodeState(sql, device.code, device.pcId, "used");
  insertDevice(sql, {
    device_id: device.deviceId,
    pc_id: device.pcId,
    token_hash: device.tokenHash,
    name: device.name,
    state: "paired",
    push_subscription_json: null,
    notify_done: 1,
    notify_failed: 1,
    paired_at: now,
  });
  return { ok: true, value: null };
}

// 表を作る（設計書 data.md の移行手順）。版は表 meta の k='schema' に持ち、足りない版だけを順に1つのトランザクションで当てる。
// 前のコードに戻して版が並びより新しいときは、何もしない。作れなければ例外のまま起動を止め、要求を断る
function migrate(storage: DurableObjectStorage): void {
  storage.transactionSync(() => {
    storage.sql.exec("CREATE TABLE IF NOT EXISTS meta (k TEXT NOT NULL PRIMARY KEY, v INTEGER NOT NULL) STRICT");
    const [row] = storage.sql.exec<{ v: number }>("SELECT v FROM meta WHERE k = 'schema'").toArray();
    const current = row?.v ?? 0;
    if (current >= migrations.length) {
      return;
    }
    for (const statement of migrations.slice(current)) {
      storage.sql.exec(statement);
    }
    storage.sql.exec(
      "INSERT INTO meta (k, v) VALUES ('schema', ?) ON CONFLICT (k) DO UPDATE SET v = excluded.v",
      migrations.length,
    );
  });
}

// マップが指す画像のハッシュ（重ねない）
function imageHashesOf(map: PublicMap): Set<string> {
  const hashes = new Set<string>();
  for (const video of map.videos) {
    for (const hash of [video.start_image_hash, video.cut_image_hash]) {
      if (hash !== null) {
        hashes.add(hash);
      }
    }
  }
  return hashes;
}

// PC の Durable Object（pc_id ごとに1つ）。PC との常時の接続を、休止できる WebSocket で保つ
// （設計書「取り次ぎ役との常時の接続（PC）」）
export class PcRelay extends DurableObject<Env> {
  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    void ctx.blockConcurrencyWhile(() => {
      migrate(ctx.storage);
      return Promise.resolve();
    });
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
    if (!parsed.success) {
      // 未知の type の1通は記録して無視する（設計書「取り次ぎ役との常時の接続（PC）」の要求の欠落と未知項目）
      const typed = typedMessageSchema.safeParse(value);
      if (typed.success && typed.data.type === "issue_code") {
        this.rejectIssueCode(ws, value);
        return;
      }
      logEvent({ type: typed.success ? typed.data.type : "unknown" });
      return;
    }
    switch (parsed.data.type) {
      case "ping": {
        ws.send(pongText);
        return;
      }
      case "issue_code": {
        this.issueCode(ws, parsed.data, Date.now());
      }
    }
  }

  // スマホをつなぐ（設計書「コードでスマホをつなぐ」）。形と6けたは窓口が確かめた。鍵の乱数とハッシュは先に作り、
  // 検査と書き込みは1つのトランザクションで行う（同じコードを2台が同時に送っても1台だけがつなげる）。
  // 確定の後に、hello を受けた接続へ paired を送る
  // スマホの鍵のハッシュが、この PC の paired のスマホのものか（外した revoked の鍵は使えない）
  isPairedDevice(tokenHash: string): boolean {
    const row = findDevice(this.ctx.storage.sql, tokenHash);
    return row?.pc_id === this.env.PC_ID && row.state === "paired";
  }

  async pair(input: PairRequest, now: number): Promise<HubResult<PairResult>> {
    const deviceId = crypto.randomUUID();
    const { token, tokenHash } = await newDeviceToken();
    const { sql } = this.ctx.storage;
    const device = { code: input.code, pcId: this.env.PC_ID, deviceId, tokenHash, name: input.device_name };
    const result = this.ctx.storage.transactionSync(() => pairInTransaction(sql, device, now));
    if (!result.ok) {
      logEvent({ type: "pair", code: result.code });
      return result;
    }
    this.sendPaired(JSON.stringify({ type: "paired", device_id: deviceId, name: input.device_name, paired_at: now }));
    logEvent({ type: "paired" });
    return { ok: true, value: { device_id: deviceId, device_token: token } };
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
    // 閉じる知らせに答えて閉じ終える。もう閉じていれば何もしない
    try {
      ws.close(code, "closed");
    } catch {
      // もう閉じている
    }
  }

  // 置いてある公開の情報より古い revision なら、置いてある revision を返す（設計書「公開の情報を置く・消す」の検査順の revision の大小）
  staleRevision(slug: string, revision: number): number | undefined {
    const row = findPublicMap(this.ctx.storage.sql, slug);
    return row !== undefined && row.revision > revision ? row.revision : undefined;
  }

  // 公開の情報の全体を置き換える。同じ revision の再送は同じ結果にし、古い revision は STALE で無視する。
  // マップが置いていない画像を指せば FAILED（field=map）で断り、置けたら新しいマップが指さない同じ slug の画像を消す
  putMap(slug: string, input: PutMapRequest, now: number): HubResult<{ revision: number }> {
    const { sql } = this.ctx.storage;
    return this.ctx.storage.transactionSync((): HubResult<{ revision: number }> => {
      const row = findPublicMap(sql, slug);
      if (row !== undefined && row.revision > input.revision) {
        return { ok: false, code: "STALE", revision: row.revision };
      }
      const stored = new Set(listPublicImage(sql, slug));
      const wanted = imageHashesOf(input.map);
      if ([...wanted].some((hash) => !stored.has(hash))) {
        return { ok: false, code: "FAILED", field: "map" };
      }
      insertPublicMap(sql, {
        slug,
        pc_id: this.env.PC_ID,
        revision: input.revision,
        viewer: input.viewer,
        passphrase_json: input.passphrase === null ? null : JSON.stringify(input.passphrase),
        map_json: JSON.stringify(input.map),
        updated_at: now,
      });
      for (const hash of stored) {
        if (!wanted.has(hash)) {
          deletePublicImage(sql, slug, hash);
        }
      }
      return { ok: true, value: { revision: input.revision } };
    });
  }

  // 公開の情報と slug の画像を全て消す。無くても成功にする。置いてある公開の情報より古い revision は STALE で無視する
  deleteMap(slug: string, revision: number): HubResult<Record<string, never>> {
    const { sql } = this.ctx.storage;
    return this.ctx.storage.transactionSync((): HubResult<Record<string, never>> => {
      const row = findPublicMap(sql, slug);
      if (row !== undefined && row.revision > revision) {
        return { ok: false, code: "STALE", revision: row.revision };
      }
      deletePublicMap(sql, slug);
      deletePublicImage(sql, slug);
      return { ok: true, value: {} };
    });
  }

  // 画像を1枚置く。同じハッシュの再送も成功にする（本体とハッシュが合うことは窓口が確かめた）
  putImage(slug: string, imageHash: string, bytes: ArrayBuffer, now: number): HubResult<{ image_hash: string }> {
    insertPublicImage(this.ctx.storage.sql, {
      slug,
      image_hash: imageHash,
      content_type: "image/jpeg",
      bytes,
      created_at: now,
    });
    return { ok: true, value: { image_hash: imageHash } };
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
    // この PC の表 relay_devices の全ての行（paired と revoked）を返す
    const devices = listDevice(this.ctx.storage.sql, this.env.PC_ID).map(({ device_id, name, state }) => ({
      device_id,
      name,
      state,
    }));
    ws.send(JSON.stringify({ type: "hello_ok", devices }));
    logEvent({ type: "hello_ok" });
  }

  // つなぎ込みのコードを作る（設計書「つなぎ込みのコードを作る」）。検査順の1つ目（PC の認証済みの接続か）は、
  // hello を受けた接続だけがここに来ることで満たす。2つ目（paired のスマホが5台より少ないか）に通らなければ、
  // 何も書かずに DEVICE_LIMIT を返す。期限から1日過ぎた行を消し、前の有効なコードを無効にして、どの行とも重ならない新しいコードを作る
  private issueCode(ws: WebSocket, message: IssueCode, now: number): void {
    const { sql } = this.ctx.storage;
    const pcId = this.env.PC_ID;
    if (pairedDeviceCount(sql, pcId) >= maxPairedDevices) {
      ws.send(JSON.stringify({ type: "issue_code_result", id: message.id, code: "DEVICE_LIMIT" }));
      logEvent({ type: "issue_code_result", id: message.id, code: "DEVICE_LIMIT" });
      return;
    }
    const expiresAt = now + pairingCodeLifetimeMs;
    const code = this.ctx.storage.transactionSync(() => {
      deletePairingCode(sql, now - pairingCodeRetentionMs);
      updatePairingCode(sql, pcId);
      // 主キーは (code, pc_id) で、使用済みと無効の行も1日残るので、残っている全ての行と重ならない数字にする
      let candidate = randomPairingCode();
      while (findPairingCode(sql, candidate, pcId) !== undefined) {
        candidate = randomPairingCode();
      }
      insertPairingCode(sql, {
        code: candidate,
        pc_id: pcId,
        state: "active",
        expires_at: expiresAt,
        failed_attempts: 0,
      });
      return candidate;
    });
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
