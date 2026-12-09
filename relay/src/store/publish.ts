import type { HubResult } from "../hub";
import type { PublicMap, PutMapRequest } from "../schemas/pc-publish";
import { deletePassphraseAttempt, findPassphraseAttempt, insertPassphraseAttempt } from "./passphrase-attempts";
import { deletePublicImage, insertPublicImage, listPublicImage } from "./public-images";
import type { PublicMapSummaryRow } from "./public-maps";
import { deletePublicMap, findPublicMap, insertPublicMap } from "./public-maps";

// 公開の情報と画像を置く・消す（設計書「公開の情報を置く・消す」）。表 relay_public_maps と relay_public_images をまとめて扱う。
// 呼ぶのは hub.ts だけで、InTransaction の関数は hub.ts が1つのトランザクションの中で呼ぶ

// 公開中のプロジェクトの一覧（設計書「公開中のプロジェクトの一覧を取る」）は public-maps.ts の1文で足りるので、
// hub.ts が public-maps.ts を直に import しないよう、ここから書き出す
export type { PublicMapSummaryRow };
export { listPublicMap } from "./public-maps";
// 公開ページの画像を取る（設計書「公開ページの画像を取る」）も1文で足りるので、同じくここから書き出す
export { findPublicImage } from "./public-images";

export type PutMapInput = { slug: string; pcId: string; request: PutMapRequest; now: number };
export type PutImageInput = { slug: string; imageHash: string; bytes: ArrayBuffer; now: number };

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

// 置いてある公開の情報より古い revision なら、置いてある revision を返す（設計書「公開の情報を置く・消す」の検査順の revision の大小）
export function staleMapRevision(sql: SqlStorage, slug: string, revision: number): number | undefined {
  const row = findPublicMap(sql, slug);
  return row !== undefined && row.revision > revision ? row.revision : undefined;
}

// 公開の情報の全体を置き換える。同じ revision の再送は同じ結果にし、古い revision は STALE で無視する。
// マップが置いていない画像を指せば FAILED（field=map）で断り、置けたら新しいマップが指さない同じ slug の画像を消す
export function putMapInTransaction(sql: SqlStorage, input: PutMapInput): HubResult<{ revision: number }> {
  const { slug, request } = input;
  const row = findPublicMap(sql, slug);
  if (row !== undefined && row.revision > request.revision) {
    return { ok: false, code: "STALE", revision: row.revision };
  }
  const stored = new Set(listPublicImage(sql, slug));
  const wanted = imageHashesOf(request.map);
  if ([...wanted].some((hash) => !stored.has(hash))) {
    return { ok: false, code: "FAILED", field: "map" };
  }
  insertPublicMap(sql, {
    slug,
    pc_id: input.pcId,
    revision: request.revision,
    viewer: request.viewer,
    passphrase_json: request.passphrase === null ? null : JSON.stringify(request.passphrase),
    map_json: JSON.stringify(request.map),
    updated_at: input.now,
  });
  for (const hash of stored) {
    if (!wanted.has(hash)) {
      deletePublicImage(sql, slug, hash);
    }
  }
  return { ok: true, value: { revision: request.revision } };
}

// 公開の情報と slug の画像を全て消す。無くても成功にする。置いてある公開の情報より古い revision は STALE で無視する
export function deleteMapInTransaction(
  sql: SqlStorage,
  slug: string,
  revision: number,
): HubResult<Record<string, never>> {
  const row = findPublicMap(sql, slug);
  if (row !== undefined && row.revision > revision) {
    return { ok: false, code: "STALE", revision: row.revision };
  }
  deletePublicMap(sql, slug);
  deletePublicImage(sql, slug);
  deletePassphraseAttempt(sql, slug);
  return { ok: true, value: {} };
}

// 画像を1枚置く。同じハッシュの再送も成功にする（本体とハッシュが合うことは窓口が確かめた）
export function putImage(sql: SqlStorage, image: PutImageInput): void {
  insertPublicImage(sql, {
    slug: image.slug,
    image_hash: image.imageHash,
    content_type: "image/jpeg",
    bytes: image.bytes,
    created_at: image.now,
  });
}

// 合言葉の塩・反復回数・ハッシュ（PC が置いた passphrase_json。16進の小文字）
export type StoredPassphrase = { salt: string; iterations: number; hash: string };

// 見る人に渡す公開の情報（設計書「マップの情報を取る」）。合言葉の要るものは、照合に使う値と、この住所を止めているかを添える
export type ViewerMap =
  | { viewer: "link"; mapJson: string }
  | { viewer: "passphrase"; mapJson: string; passphrase: StoredPassphrase; locked: boolean };

// 照合の後の答え。WRONG_PASSPHRASE は間違えた、RATE_LIMITED は止めている
export type PassphraseVerdict = "matched" | "WRONG_PASSPHRASE" | "RATE_LIMITED";

// 5回目の間違いで、今 + 900000 ミリ秒まで止める（設計書「マップの情報を取る」の検査順と表 relay_passphrase_attempts）
const maxFailedCount = 5;
const lockMs = 900_000;

// 止める期限の中か。期限と等しい時刻は期限切れにする（relay の rules 4.1）
function isLocked(lockedUntil: number | null, now: number): boolean {
  return lockedUntil !== null && now < lockedUntil;
}

function parsePassphrase(json: string | null): StoredPassphrase | undefined {
  if (json === null) {
    return undefined;
  }
  const value: unknown = JSON.parse(json);
  if (
    typeof value === "object" &&
    value !== null &&
    "salt" in value &&
    typeof value.salt === "string" &&
    "iterations" in value &&
    typeof value.iterations === "number" &&
    "hash" in value &&
    typeof value.hash === "string"
  ) {
    return { salt: value.salt, iterations: value.iterations, hash: value.hash };
  }
  return undefined;
}

// slug の公開の情報を見る人の向けに取る。無ければ undefined。合言葉の値が読めなければ例外にする（hub.ts が FAILED にする）
export function findViewerMap(sql: SqlStorage, slug: string, clientKey: string, now: number): ViewerMap | undefined {
  const row = findPublicMap(sql, slug);
  if (row === undefined) {
    return undefined;
  }
  if (row.viewer === "link") {
    return { viewer: "link", mapJson: row.map_json };
  }
  const passphrase = parsePassphrase(row.passphrase_json);
  if (passphrase === undefined) {
    throw new Error("passphrase_json を読めない");
  }
  const attempt = findPassphraseAttempt(sql, slug, clientKey);
  return {
    viewer: "passphrase",
    mapJson: row.map_json,
    passphrase,
    locked: isLocked(attempt?.locked_until ?? null, now),
  };
}

export type PassphraseAttemptInput = { slug: string; clientKey: string; matched: boolean; now: number };

// 照合の結果を記録する。照合の間に別の要求が止めたかもしれないので、止めているかを読み直してから数える。
// 正しければ行を消し、間違いなら数え、5回目で止める。期限を過ぎた行は0から数え直す。
// 5回目の間違いの答えは、確認条件 C043 の「5回目から RATE_LIMITED」に合わせて RATE_LIMITED にする（作業役の案（人の確認待ち、#89））
export function recordPassphraseAttemptInTransaction(
  sql: SqlStorage,
  input: PassphraseAttemptInput,
): PassphraseVerdict {
  const { slug, clientKey, now } = input;
  const row = findPassphraseAttempt(sql, slug, clientKey);
  if (isLocked(row?.locked_until ?? null, now)) {
    return "RATE_LIMITED";
  }
  if (input.matched) {
    deletePassphraseAttempt(sql, slug, clientKey);
    return "matched";
  }
  const restart = row === undefined || row.locked_until !== null;
  const failedCount = restart ? 1 : row.failed_count + 1;
  const locked = failedCount >= maxFailedCount;
  insertPassphraseAttempt(sql, {
    slug,
    client_key: clientKey,
    failed_count: failedCount,
    locked_until: locked ? now + lockMs : null,
    updated_at: now,
  });
  return locked ? "RATE_LIMITED" : "WRONG_PASSPHRASE";
}
