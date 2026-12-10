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
  // つないでいないのに PC の記録を読もうとした。文は人が決めた（2026-12-09、PR #260 の質問で答えた）
  DEVICE_NOT_PAIRED: {
    title: "PCとつないでいません。",
    description: "設定で、PCに出るコードを入れてつないでください。",
  },
  // PC からこのスマホを外した。文は人が決めた（2026-12-09、PR #260 の質問で答えた）
  UNAUTHORIZED: {
    title: "このスマホはPCから外されています。",
    description: "設定で、PCに出るコードを入れてつなぎ直してください。",
  },
  // 題はデザインの帯の「PCとつながっていません」。PC の側で直るので、読み直しを勧める（読み直しを出すことは人が決めた（2026-12-09、PR #260 の質問で答えた）。
  // 説明の文は人が決めた（2026-12-10、PR #260 の質問で答えた））
  PC_OFFLINE: {
    title: "PCとつながっていません。",
    description: "PCでアプリを起動して取り次ぎ役とつながったら、もう一度読み込んでください。",
  },
  // PC の記録にこのスマホが無い（PC が記録できなかった）。鍵は残し、PC が次に取り次ぎ役とつないだときに記録し直す。
  // 文は人が決めた（2026-12-09、PR #260 の質問で答えた）
  DEVICE_NOT_FOUND: {
    title: "PCにこのスマホの記録がありません。",
    description: "PCでアプリを起動し直してから、もう一度読み込んでください。",
  },
  // 待ち時間を過ぎた。読取りは何度送ってもよいので、読み直しを勧める。文は人が決めた（2026-12-09、PR #260 の質問で答えた）
  RESULT_UNKNOWN: {
    title: "PCから答えが届きませんでした。",
    description: "しばらくしてからもう一度読み込んでください。",
  },
  // 取り次ぎ役がこのアプリの取り決めの版を受けない（426）。題は設計書「スマホの操作を取り次ぐ」の文。
  // 説明の文は人が決めた（2026-12-10、PR #266 の質問で答えた）
  APP_UPDATE_REQUIRED: {
    title: "スマホアプリを新しい版にしてください。",
    description: "PCで作った新しい版のアプリを入れてから、もう一度お試しください。",
  },
  // PC の画面と同じ文
  PROJECT_NOT_FOUND: {
    title: "プロジェクトが見つかりませんでした。",
    description: "プロジェクトの一覧から選び直してください。",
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
