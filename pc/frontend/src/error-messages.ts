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
  PROJECT_INVALID_PROJECT_ID: {
    title: "プロジェクトの指定が正しくありません。",
    description: "プロジェクトの一覧から選び直してください。",
  },
  PROJECT_NOT_FOUND: {
    title: "プロジェクトが見つかりませんでした。",
    description: "プロジェクトの一覧から選び直してください。",
  },
  PROJECT_INVALID_NAME: {
    title: "名前が正しくありません。",
    description: "前後の空白を除いて、1文字以上100文字以下で入れてください。",
  },
  PROJECT_INVALID_DESCRIPTION: {
    title: "説明が長すぎます。",
    description: "1000文字以下にしてください。",
  },
  FOLDER_FAILED: {
    title: "プロジェクトのフォルダを作れませんでした。",
    description: "作業フォルダに書き込めるかを確かめてから、もう一度お試しください。",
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

// errorReason は、中核が返した AppError の理由（error.cause.reason。FOLDER_FAILED の OS の理由）を返す。無ければ undefined
export function errorReason(error: unknown): string | undefined {
  if (error instanceof Error && typeof error.cause === "object" && error.cause !== null && "reason" in error.cause) {
    const { reason } = error.cause;
    if (typeof reason === "string" && reason !== "") {
      return reason;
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
