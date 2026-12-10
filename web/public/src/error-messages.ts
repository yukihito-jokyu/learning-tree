import { PubError } from "./pub-client";

export type ErrorText = { title: string; description: string };

const messages: Record<string, ErrorText> = {
  // 設計書「公開中のプロジェクトの一覧を取る」の FAILED
  FAILED: {
    title: "公開中のプロジェクトを読み込めませんでした。",
    description: "しばらくしてからもう一度お試しください。",
  },
  // 設計書「マップの情報を取る」の NOT_FOUND（公開していない・やめた）。文は人が決めた（2026-12-10、PR #267 の質問で答えた）
  NOT_FOUND: {
    title: "このプロジェクトは公開されていません。",
    description: "公開をやめたか、住所が違います。公開中のプロジェクトから選び直してください。",
  },
  RELAY_UNAVAILABLE: {
    title: "ページを読み込めませんでした。",
    description: "しばらくしてからもう一度お試しください。",
  },
};

const fallback: ErrorText = { title: "うまくいきませんでした。", description: "もう一度お試しください。" };

export function errorMessage(error: unknown): ErrorText {
  if (error instanceof PubError) {
    return messages[error.code] ?? fallback;
  }
  return fallback;
}

// 合言葉の入力欄の下に出す文（設計書「公開ページ（トップ・合言葉・動画とマップ）」の保存結果）。WRONG_PASSPHRASE は設計書の文、
// RATE_LIMITED と INVALID_INPUT は人が決めた（2026-12-10、PR #267 の質問で答えた）。PASSPHRASE_REQUIRED は欄を出すだけで文を出さない
const passphraseMessages: Record<string, string> = {
  WRONG_PASSPHRASE: "合言葉が違います",
  RATE_LIMITED: "合言葉を5回間違えたため、しばらく見られません。15分ほどおいてから、もう一度お試しください。",
  PASSPHRASE_REQUIRED: "",
  // 取り次ぎ役が合言葉の形で断った（64文字を超える）。欄にも上限を付けるので、ふつうは出ない
  INVALID_INPUT: "合言葉は64文字までで入れてください。",
};

// 合言葉の入力を出す誤りなら、欄の下の文を返す（文の無いものは空）。それ以外は undefined
export function passphraseMessage(error: unknown): string | undefined {
  if (error instanceof PubError) {
    return passphraseMessages[error.code];
  }
  return undefined;
}
