import { PubError } from "./pub-client";

export type ErrorText = { title: string; description: string };

const messages: Record<string, ErrorText> = {
  // 設計書「公開中のプロジェクトの一覧を取る」の FAILED
  FAILED: {
    title: "公開中のプロジェクトを読み込めませんでした。",
    description: "しばらくしてからもう一度お試しください。",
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
