export type ErrorText = { title: string; description: string };

// 説明（description）の文は設計書に無いので人が決めた（2026-12-09、PR #254 の質問で答えた）
const messages: Record<string, ErrorText> = {
  // コードの形の誤り。文は設計書の C026 と ui.md の「スマホアプリ キューと設定」の入力検査
  DEVICE_INVALID_CODE: {
    title: "6けたの数字を入れてください。",
    description: "PCの設定に出るコードを入れてください。",
  },
  // 題は docs/detailed/app/ui.md の保存結果と features.md の文
  CODE_INVALID: {
    title: "コードが違うか期限が切れています。",
    description: "PCで新しいコードを作って、入れ直してください。",
  },
  // 題は PC の「端末を追加する」の DEVICE_LIMIT と同じ文
  DEVICE_LIMIT: {
    title: "つなげるスマホは5台までです。",
    description: "PCの設定で使っていないスマホを外してから、もう一度お試しください。",
  },
  // 取り次ぎ役の答えが無い・読めない。文は ui.md の「答えがJSONでないとき」の文
  RELAY_UNAVAILABLE: {
    title: "取り次ぎ役が答えません。",
    description: "しばらくしてからもう一度試してください。",
  },
  // 取り次ぎ役が1通の形を誤りとした（スマホのアプリと取り次ぎ役の版の食い違い）。人が決めた（2026-12-09、PR #254 の質問で答えた）
  INVALID_INPUT: {
    title: "このアプリの版では、PCとつなげません。",
    description: "アプリを新しい版にしてからお試しください。",
  },
};

const fallback: ErrorText = { title: "うまくいきませんでした。", description: "もう一度お試しください。" };

// 中核の AppError のコードを返す。コードが無ければ undefined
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
  return (code === undefined ? undefined : messages[code]) ?? fallback;
}
