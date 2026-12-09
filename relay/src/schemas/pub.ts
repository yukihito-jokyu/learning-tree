import { z } from "zod";

// 公開ページの窓口の形（設計書 publish/interfaces.md「マップの情報を取る」の要求の項目）。未知のキーは断るので strictObject にする。
// 合言葉は PC が作る12文字なので、64文字を上限にして長すぎる本文で PBKDF2 を回さない（上限は作業役の案（人の確認待ち、#89））
const maxPassphraseLength = 64;

export const mapRequestSchema = z.strictObject({
  passphrase: z.string().max(maxPassphraseLength).nullable().optional(),
});

export type MapRequest = z.infer<typeof mapRequestSchema>;
