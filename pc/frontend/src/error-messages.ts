type ErrorText = { title: string; description: string };

const messages: Record<string, ErrorText> = {
  APP_SETTING_INVALID_KEY: {
    title: "この設定はまだ保存できません。",
    description: "アプリを新しい版にしてからお試しください。",
  },
  APP_SETTING_INVALID_VALUE: {
    title: "このフォルダは使えません。",
    description: "書き込める既存のフォルダを選び直してください。",
  },
  SAVE_FAILED: { title: "保存できませんでした。", description: "もう一度お試しください。" },
  INTERNAL: { title: "読み込めませんでした。", description: "アプリを起動し直してください。" },
};

const fallback: ErrorText = { title: "うまくいきませんでした。", description: "もう一度お試しください。" };

// errorCode は、中核が返した AppError のコード（error.cause.code）を返す。コードがなければ undefined
export function errorCode(error: unknown): string | undefined {
  if (error instanceof Error && typeof error.cause === "object" && error.cause !== null && "code" in error.cause) {
    const { code } = error.cause;
    if (typeof code === "string") {
      return code;
    }
  }
  return undefined;
}

export function errorMessage(error: unknown): ErrorText {
  const code = errorCode(error);
  if (code === undefined) {
    return fallback;
  }
  return messages[code] ?? fallback;
}
