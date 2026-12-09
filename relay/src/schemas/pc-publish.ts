import { z } from "zod";

// PC が置く公開の情報の形（設計書 publish/interfaces.md「公開の情報を置く・消す」の要求の項目）。
// 未知のキーは断る（設計書の要求の欠落と未知項目）ので strictObject にする。
// PC との常時の接続の1通（schemas/pc.ts）とは窓口の経路が違うので、ファイルを分ける

// slug は英小文字と数字の12文字（設計書）
export const slugSchema = z.string().regex(/^[a-z0-9]{12}$/u);
// 画像のハッシュは SHA-256 の16進数64文字（設計書）
export const imageHashSchema = z.string().regex(/^[0-9a-f]{64}$/u);
export const revisionSchema = z.number().int().min(0);

// 合言葉の塩（16バイト）とハッシュ（32バイト）は16進の小文字で送る（設計書 publish/data.md の publications の列の長さ）
const saltPattern = /^[0-9a-f]{32}$/u;
const hashPattern = /^[0-9a-f]{64}$/u;
// 反復回数は 1,000〜100,000 回（設計書の判断「合言葉はPCアプリが自動で作る」。Workers が受ける上限が 100,000 回）
const minIterations = 1000;
const maxIterations = 100_000;
// 文字数の上限（題 100・説明 1000。設計書の用語の文字数の上限）
const maxTitleLength = 100;
const maxTermLength = 1000;
// YouTube の動画の ID は英数字と - _ の1〜64文字（PC の youtubeupload.ParseID と同じ上限）
const youtubeVideoIdPattern = /^[\w-]{1,64}$/u;

const passphraseSchema = z.strictObject({
  salt: z.string().regex(saltPattern),
  iterations: z.number().int().min(minIterations).max(maxIterations),
  hash: z.string().regex(hashPattern),
});

const nonNegativeInt = z.number().int().min(0);

const mapVideoSchema = z.strictObject({
  id: z.uuid(),
  title: z.string().min(1).max(maxTitleLength),
  parent_video_id: z.uuid().nullable(),
  cut_time_ms: nonNegativeInt.nullable(),
  term: z.string().max(maxTermLength).nullable(),
  duration_ms: nonNegativeInt,
  youtube_video_id: z.string().regex(youtubeVideoIdPattern),
  start_image_hash: imageHashSchema.nullable(),
  cut_image_hash: imageHashSchema.nullable(),
});

const mapSchema = z.strictObject({
  name: z.string().min(1).max(maxTitleLength),
  videos: z.array(mapVideoSchema),
});

export type PublicMap = z.infer<typeof mapSchema>;

// PUT /pc/maps/{slug} の本文。viewer=passphrase では passphrase が要り、link では null にする
export const putMapRequestSchema = z
  .strictObject({
    revision: revisionSchema,
    viewer: z.enum(["link", "passphrase"]),
    passphrase: passphraseSchema.nullable(),
    map: mapSchema,
  })
  .refine((value) => (value.viewer === "passphrase") === (value.passphrase !== null), { path: ["passphrase"] });

export type PutMapRequest = z.infer<typeof putMapRequestSchema>;

// 検査順（PC の鍵、slug の形、revision の大小、項目）のため、本文から revision だけを先に読む形
export const revisionOnlySchema = z.object({ revision: revisionSchema });
