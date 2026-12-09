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
