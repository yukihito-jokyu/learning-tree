import type { HubResult } from "../hub";
import type { PublicMap, PutMapRequest } from "../schemas/pc-publish";
import { deletePublicImage, insertPublicImage, listPublicImage } from "./public-images";
import type { PublicMapSummaryRow } from "./public-maps";
import { deletePublicMap, findPublicMap, insertPublicMap, listPublicMap } from "./public-maps";

// 公開の情報と画像を置く・消す（設計書「公開の情報を置く・消す」）。表 relay_public_maps と relay_public_images をまとめて扱う。
// 呼ぶのは hub.ts だけで、InTransaction の関数は hub.ts が1つのトランザクションの中で呼ぶ

// hub.ts が一覧の行の型を public-maps.ts から直に import しないよう、ここから書き出す
export type { PublicMapSummaryRow };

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

// 公開中のプロジェクトの一覧（設計書「公開中のプロジェクトの一覧を取る」）。誰でも見られる（link）ものだけを、名前・slug の順に返す
export function listLinkProjects(sql: SqlStorage): PublicMapSummaryRow[] {
  return listPublicMap(sql);
}
