import { z } from "zod";

// スマホの名前は1〜40文字（設計書「コードでスマホをつなぐ」の要求の項目）。前後の空白を除いてから数え、除いた名前を保存して
// PC へ渡す（PC の device.New の strings.TrimSpace と同じ。人が決めた（2026-12-09、PR #254 の質問で答えた））。
// 文字は Unicode のコードポイントで数える（PC の device.New の utf8.RuneCountInString と同じ数え方。作業役の案（人の確認待ち、#75））
const maxDeviceNameLength = 40;

// コードは6けたの数字（設計書の制約 ^[0-9]{6}$）
export const pairingCodePattern = /^[0-9]{6}$/u;

// 設計書の検査順は「JSON の形」→「コードが6けたの数字か」なので、形ではコードを文字列とだけ確かめ、6けたは api.ts で見る。
// 未知のキーは拒否する（設計書の要求の欠落と未知項目）ので strictObject にする
export const pairRequestSchema = z.strictObject({
  code: z.string(),
  device_name: z
    .string()
    .trim()
    .min(1)
    .refine((value) => Array.from(value).length <= maxDeviceNameLength),
});

export type PairRequest = z.infer<typeof pairRequestSchema>;
