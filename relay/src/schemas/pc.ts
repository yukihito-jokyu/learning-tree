import { z } from "zod";

// PC から取り次ぎ役への1通の形（設計書「取り次ぎ役との常時の接続（PC）」の要求の項目）。
// protocol_version は整数だけを形で確かめ、版の一致は hub.ts で見る（違えば VERSION_MISMATCH を返すため）
export const helloSchema = z.object({
  type: z.literal("hello"),
  // 設計書の要求の項目どおり PC の UUID。UUID でなければ形の違う hello として閉じる（rejected を返さない）
  pc_id: z.uuid(),
  protocol_version: z.number().int(),
});

export type Hello = z.infer<typeof helloSchema>;

// つなぎ込みのコードを作る（設計書「つなぎ込みのコードを作る」）。id は対応付けの UUID。
// 未知のキーは無視せず拒否する（設計書の要求の欠落と未知項目）ので strictObject にする
export const issueCodeSchema = z.strictObject({ type: z.literal("issue_code"), id: z.uuid() });

export type IssueCode = z.infer<typeof issueCodeSchema>;

// スマホを外す（設計書「スマホを外す・名前を変える（PCから）」と「取り次ぎ役との常時の接続（PC）」の revoke_device）。
// id は対応付けの UUID、device_id は外すスマホ。未知のキーは拒否する（issue_code と同じ）。形が違えば記録して無視し、答えない。
// PC は答えを待ちきれずに relay_synced を0のまま残し、次につないだときに送り直す（人が決めた（2026-12-09、PR #258 の質問で答えた））
export const revokeDeviceSchema = z.strictObject({
  type: z.literal("revoke_device"),
  id: z.uuid(),
  device_id: z.uuid(),
});

export type RevokeDevice = z.infer<typeof revokeDeviceSchema>;

// 知らせの題の上限（設計書「知らせを送る（PCから取り次ぎ役へ）」の最大サイズ。100文字）。PC も切って送るが、取り次ぎ役でも
// コードポイントで数えて切る（FCM へ送る題を、PC の版によらず上限に収めるため）
const maxNotifyTitleLength = 100;

// 知らせを送る（設計書「知らせを送る（PCから取り次ぎ役へ）」の要求の項目）。id は知らせの UUID で、答えの notify_result も
// 同じ id にする。未知のキーは拒否する（設計書の要求の欠落と未知項目）。形が違えば revoke_device と同じく記録して無視し、
// 答えない（PC は答えを待ちきれずに pending_notifications の行を残し、送り直す）
export const notifySchema = z.strictObject({
  type: z.literal("notify"),
  id: z.uuid(),
  device_id: z.uuid(),
  kind: z.enum(["done", "failed"]),
  title: z.string().overwrite((value) => Array.from(value).slice(0, maxNotifyTitleLength).join("")),
  request_id: z.uuid(),
});

export type Notify = z.infer<typeof notifySchema>;

// スマホの操作への PC の答え（設計書「取り次ぎ役との常時の接続（PC）」の op_result。id・outcome・result・code・detail）。
// outcome は「スマホの操作を取り次ぐ」の応答の名前のうち PC が決める success・rejected・unauthorized にする
// （人が決めた（2026-12-09、PR #260 の質問で答えた））。code は PC のコード（大文字のスネークケース）
const opResultBase = { type: z.literal("op_result"), id: z.uuid() };
export const opResultSchema = z.discriminatedUnion("outcome", [
  z.object({ ...opResultBase, outcome: z.literal("success"), result: z.record(z.string(), z.unknown()) }),
  z.object({
    ...opResultBase,
    outcome: z.literal("rejected"),
    code: z.string().regex(/^[A-Z][A-Z_]*$/u),
    detail: z.record(z.string(), z.unknown()).nullable(),
  }),
  z.object({ ...opResultBase, outcome: z.literal("unauthorized") }),
]);

export type OpResult = z.infer<typeof opResultSchema>;

// hello の後に受ける1通。ping・issue_code・revoke_device・op_result・notify。
// 自動の応答（hub.ts）がぴったり同じ文字列の ping に答えるので、ここに来る ping は空白などで文字列が違うものだけ
export const pcMessageSchema = z.discriminatedUnion("type", [
  z.object({ type: z.literal("ping") }),
  issueCodeSchema,
  revokeDeviceSchema,
  opResultSchema,
  notifySchema,
]);

export type PcMessage = z.infer<typeof pcMessageSchema>;

// 形の違う issue_code に INVALID_INPUT を返すために、id だけを読む（ほかのキーは見ない）。
// id が読めれば返し、読めなければ記録だけにすることは人が決めた（2026-12-09、PR #251 の質問で答えた）。
// UUID でなければ PC の待つ id ではないので読めないものとすることは人が決めた（2026-12-09、PR #251 の質問で答えた）
export const issueCodeIdSchema = z.object({ type: z.literal("issue_code"), id: z.uuid() });

// 未知の type を記録するために、type だけを読む
export const typedMessageSchema = z.object({ type: z.string() });

// hub.ts が接続ごとに serializeAttachment に置く値（添え書き）の形。PC からの1通ではないが、読み戻すときに確かめる。
// keyHash は pc.ts が受けた時に確かめた PC_KEY_SHA256。#67 の直しの前に受けた接続と、見出しの無い要求で受けた接続には無い。
// acceptedAt は接続を受けた時刻（ミリ秒）。hello を待つ上限の直しの前に受けた接続には無い
export const attachmentSchema = z.object({
  hello: z.boolean(),
  keyHash: z.string().optional(),
  acceptedAt: z.number().optional(),
});

export type Attachment = z.infer<typeof attachmentSchema>;
