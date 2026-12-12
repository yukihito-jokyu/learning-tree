import { z } from "zod";

// スマホの名前は1〜40文字（設計書「コードでスマホをつなぐ」の要求の項目）。前後の空白を除いてから数え、除いた名前を保存して
// PC へ渡す（人が決めた（2026-12-09、PR #254 の質問で答えた））。除く空白は PC の device.New の strings.TrimSpace と同じ
// Go の unicode.IsSpace の文字（\t・\n・\v・\f・\r・U+0085 と、Unicode の Z の類）にする。JS の trim は U+0085 を除かず
// U+FEFF を除くので使わない（違うと、取り次ぎ役が通した名前を PC が断る）
// 文字は Unicode のコードポイントで数える（PC の device.New の utf8.RuneCountInString と同じ数え方。人が決めた（2026-12-09、PR #254 の質問で答えた））
const maxDeviceNameLength = 40;
const edgeSpaces = /^[\p{Z}\t\n\v\f\r\u0085]+|[\p{Z}\t\n\v\f\r\u0085]+$/gu;

// コードは6けたの数字（設計書の制約 ^[0-9]{6}$）
export const pairingCodePattern = /^[0-9]{6}$/u;

// 設計書の検査順は「JSON の形」→「コードが6けたの数字か」なので、形ではコードを文字列とだけ確かめ、6けたは api.ts で見る。
// 未知のキーは拒否する（設計書の要求の欠落と未知項目）ので strictObject にする
export const pairRequestSchema = z.strictObject({
  code: z.string(),
  device_name: z
    .string()
    .overwrite((value) => value.replaceAll(edgeSpaces, ""))
    .min(1)
    .refine((value) => Array.from(value).length <= maxDeviceNameLength),
});

export type PairRequest = z.infer<typeof pairRequestSchema>;

// スマホの操作の op（設計書「スマホの操作を取り次ぐ」の要求の項目 op）。取り次ぎ役は設計書の全ての op を受けて PC へ渡し、
// まだ作っていない op は PC が INVALID_INPUT（field=op）で断る（人が決めた（2026-12-09、PR #260 の質問で答えた））
export const opNames = [
  "list_projects",
  "list_videos",
  "list_templates",
  "list_queue",
  "create_request",
  "cancel_request",
  "retry_request",
  "get_fix_content",
  "get_image",
  "save_fix",
  "unpair_self",
  "ping",
] as const;

// client_request_id が要る作成の op（同じ節の client_request_id の制約）
const opsNeedingClientRequestId: ReadonlySet<string> = new Set(["create_request", "save_fix"]);

// POST /api/op の本文。未知の op と未知のキーは拒否する（同じ節の要求の欠落と未知項目）ので strictObject にする。
// payload は op ごとの PC の境界の項目なので、取り次ぎ役はオブジェクトであることだけを見る
export const opRequestSchema = z
  .strictObject({
    op: z.enum(opNames),
    payload: z.record(z.string(), z.unknown()),
    client_request_id: z.uuid().optional(),
  })
  .superRefine((value, context) => {
    if (opsNeedingClientRequestId.has(value.op) && value.client_request_id === undefined) {
      context.addIssue({ code: "custom", path: ["client_request_id"], message: "client_request_id is required" });
    }
  });

export type OpRequest = z.infer<typeof opRequestSchema>;

// FCM の登録トークンは英数字と :・.・-・_ の20〜4096文字（設計書「知らせの受け取りを登録する」の要求の項目 fcm_token）。
// 設計書の検査順は「JSON の形」→「トークンの形」なので、形ではトークンを文字列か null とだけ確かめ、この形は api.ts で見る
export const fcmTokenPattern = /^[0-9A-Za-z:._-]{20,4096}$/u;

// PUT /api/push の本文。fcm_token は必須で null 可（null なら届け先を消す）、notify_done・notify_failed は必須の boolean。
// 未知のキーは拒否する（同じ節の要求の欠落と未知項目）ので strictObject にする
export const pushRequestSchema = z.strictObject({
  fcm_token: z.string().nullable(),
  notify_done: z.boolean(),
  notify_failed: z.boolean(),
});

export type PushRequest = z.infer<typeof pushRequestSchema>;
