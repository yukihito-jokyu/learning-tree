import type { HubResult } from "../hub";
import type { PublicMap, PutMapRequest } from "../schemas/pc-publish";
import type { PassphraseAttemptRow } from "./passphrase-attempts";
import { deletePassphraseAttempt, findPassphraseAttempt, insertPassphraseAttempt } from "./passphrase-attempts";
import { deletePublicImage, findPublicImage, insertPublicImage, listPublicImage } from "./public-images";
import type { PublicMapSummaryRow } from "./public-maps";
import { deletePublicMap, findPublicMap, insertPublicMap } from "./public-maps";

// 公開の情報と画像を置く・消す（設計書「公開の情報を置く・消す」）。表 relay_public_maps と relay_public_images をまとめて扱う。
// 呼ぶのは hub.ts だけで、InTransaction の関数は hub.ts が1つのトランザクションの中で呼ぶ

// 公開中のプロジェクトの一覧（設計書「公開中のプロジェクトの一覧を取る」）は public-maps.ts の1文で足りるので、
// hub.ts が public-maps.ts を直に import しないよう、ここから書き出す
export type { PublicMapSummaryRow };
export { listPublicMap } from "./public-maps";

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
  | { viewer: "passphrase"; mapJson: string; passphraseJson: string; passphrase: StoredPassphrase; locked: boolean };

// 照合の後の答え。通したなら、記録と同じトランザクションで読み直したマップを返す。WRONG_PASSPHRASE は間違えた（または照合の間に
// 合言葉を作り直した）、RATE_LIMITED は止めている、NOT_FOUND は照合の間に公開をやめた
export type PassphraseVerdict =
  { matched: true; mapJson: string } | { matched: false; code: "WRONG_PASSPHRASE" | "RATE_LIMITED" | "NOT_FOUND" };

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
  if (passphrase === undefined || row.passphrase_json === null) {
    throw new Error("passphrase_json を読めない");
  }
  const attempt = findPassphraseAttempt(sql, slug, clientKey);
  return {
    viewer: "passphrase",
    mapJson: row.map_json,
    passphraseJson: row.passphrase_json,
    passphrase,
    locked: isLocked(attempt?.locked_until ?? null, now),
  };
}

// passphraseJson は照合に使った置いた合言葉の値（findViewerMap の passphraseJson）
export type PassphraseAttemptInput = {
  slug: string;
  clientKey: string;
  passphraseJson: string;
  matched: boolean;
  now: number;
};

// 間違いを1回数え、5回目で止める。期限を過ぎた行は0から数え直す。
// 5回目の間違いの答えは、確認条件 C043 の「5回目から RATE_LIMITED」に合わせて RATE_LIMITED にする（人が決めた（2026-12-10、PR #267 の質問で答えた））
function countWrong(
  sql: SqlStorage,
  input: PassphraseAttemptInput,
  row: PassphraseAttemptRow | undefined,
): PassphraseVerdict {
  const restart = row === undefined || row.locked_until !== null;
  const failedCount = restart ? 1 : row.failed_count + 1;
  const locked = failedCount >= maxFailedCount;
  insertPassphraseAttempt(sql, {
    slug: input.slug,
    client_key: input.clientKey,
    failed_count: failedCount,
    locked_until: locked ? input.now + lockMs : null,
    updated_at: input.now,
  });
  return { matched: false, code: locked ? "RATE_LIMITED" : "WRONG_PASSPHRASE" };
}

// 照合の結果を記録する。照合（PBKDF2）の間に公開をやめたり合言葉を作り直したり、別の要求が止めたりしたかもしれないので、
// 公開の情報と止めているかを読み直してから数える。公開をやめていれば NOT_FOUND で何も書かない（行を残さない）。
// 見る人を link に変えていれば、合言葉は要らないので何も書かずに今のマップを返す（人が決めた（2026-12-10、PR #267 の質問で答えた））。
// 合言葉を作り直していれば、古い合言葉では通さず数えもせずに WRONG_PASSPHRASE を返す（人が決めた（2026-12-10、PR #267 の質問で答えた））。
// 正しければ行を消し、今のマップを返す
export function recordPassphraseAttemptInTransaction(
  sql: SqlStorage,
  input: PassphraseAttemptInput,
): PassphraseVerdict {
  const { slug, clientKey, now } = input;
  const map = findPublicMap(sql, slug);
  if (map === undefined) {
    return { matched: false, code: "NOT_FOUND" };
  }
  if (map.viewer === "link") {
    return { matched: true, mapJson: map.map_json };
  }
  if (map.passphrase_json !== input.passphraseJson) {
    return { matched: false, code: "WRONG_PASSPHRASE" };
  }
  const row = findPassphraseAttempt(sql, slug, clientKey);
  if (isLocked(row?.locked_until ?? null, now)) {
    return { matched: false, code: "RATE_LIMITED" };
  }
  if (input.matched) {
    deletePassphraseAttempt(sql, slug, clientKey);
    return { matched: true, mapJson: map.map_json };
  }
  return countWrong(sql, input, row);
}

// マップが指す画像のハッシュか（設計書の確認条件 C042「マップに無いハッシュは NOT_FOUND」）
function mapHasImage(mapJson: string, imageHash: string): boolean {
  const value: unknown = JSON.parse(mapJson);
  if (typeof value !== "object" || value === null || !("videos" in value) || !Array.isArray(value.videos)) {
    return false;
  }
  return value.videos.some(
    (video: unknown) =>
      typeof video === "object" &&
      video !== null &&
      (("start_image_hash" in video && video.start_image_hash === imageHash) ||
        ("cut_image_hash" in video && video.cut_image_hash === imageHash)),
  );
}

// 公開ページの画像の本体（設計書「公開ページの画像を取る」）。公開の情報が無いか、今のマップが指さない画像なら undefined
// （画像は公開の情報より先に置くので、マップを置く前や、次の反映のために置いた画像を返さない。人が決めた（2026-12-10、PR #267 の質問で答えた））
export function findViewerImage(sql: SqlStorage, slug: string, imageHash: string): ArrayBuffer | undefined {
  const map = findPublicMap(sql, slug);
  if (map === undefined || !mapHasImage(map.map_json, imageHash)) {
    return undefined;
  }
  return findPublicImage(sql, slug, imageHash);
}
