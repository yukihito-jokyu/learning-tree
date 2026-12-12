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
  // ここから下は頼む画面（ui.md の「スマホアプリ 頼む」）で PC が断ったときの文。PC の画面と同じ文にする（mobile-implement の
  // patterns 5 の6）。スマホの画面に合わせて説明の文を変えたものは、人が決めた（2026-12-10、PR #270 の質問で答えた）
  VIDEO_INVALID_TITLE: {
    title: "題が正しくありません。",
    description: "前後の空白を除いて、1文字以上100文字以下で入れてください。",
  },
  REQUEST_INVALID_DESCRIPTION: { title: "解説する内容が長すぎます。", description: "4000文字以下にしてください。" },
  VIDEO_INVALID_TERM: {
    title: "用語が正しくありません。",
    description: "前後の空白を除いて、1文字以上100文字以下で入れてください。",
  },
  VIDEO_INVALID_CUT_TIME_MS: {
    title: "時刻が動画の長さの外です。",
    description: "0:00 から、切り出し元の長さより前の時刻を入れてください。",
  },
  REQUEST_INVALID_TEMPLATE_ID: {
    title: "このテンプレートは使えません。",
    description: "保存した、この種類のテンプレートを選び直してください。",
  },
  REQUEST_INVALID_AGENT: {
    title: "作成のAIが正しくありません。",
    description: "Claude Code か Codex を選んでください。",
  },
  TEMPLATE_NOT_FOUND: {
    title: "テンプレートが見つかりませんでした。",
    description: "テンプレートを選び直してください。",
  },
  // 題は PC の画面と同じ文。説明は、動画の一覧に戻るスマホの画面に合わせた
  VIDEO_NOT_FOUND: {
    title: "動画が見つかりませんでした。",
    description: "削除されたかもしれません。動画を選び直してください。",
  },
  // 派生の切り出し元が完了でなくなった（作り直している）。題は PC の画面と同じ文
  STATE_CONFLICT: {
    title: "今の状態ではこの操作はできません。",
    description: "一覧を読み直してから、もう一度お試しください。",
  },
  // 題は ui.md の「選んだAIがPCでつながっていません」
  AGENT_OFFLINE: {
    title: "選んだAIがPCでつながっていません。",
    description: "PCで作成のAIをつなぐか、ほかのAIを選んでから、もう一度送ってください。",
  },
  // スマホではモデルを選ばないので、PC の設定で直す（ui.md の文。人が決めた（2026-12-07、PR #196））
  REQUEST_INVALID_MODEL: {
    title: "PCの設定の既定のモデルが使えません。",
    description: "PCの設定で選び直してください。",
  },
  // ここから下はキューの画面（ui.md の「スマホアプリ キューと設定」）で PC が断ったときの文。題は PC の画面と同じ文。説明は、PC の画面の
  // 「保存」の文を、スマホのキューの画面に合わせて直した（人が決めた（2026-12-10、PR #276 の質問で答えた））
  REQUEST_NOT_FOUND: {
    title: "依頼が見つかりませんでした。",
    description: "作成キューの一覧から選び直してください。",
  },
  REQUEST_INVALID_REQUEST_ID: {
    title: "依頼が見つかりませんでした。",
    description: "作成キューの一覧から選び直してください。",
  },
  REVISION_CONFLICT: {
    title: "別の画面で変わりました。",
    description: "作成キューを読み直しました。確かめてから、もう一度お試しください。",
  },
  PARENT_DELETED: {
    title: "切り出し元の動画が削除されています。",
    description: "PCで削除した動画を元に戻してから、もう一度お試しください。",
  },
  SAVE_FAILED: { title: "保存できませんでした。", description: "もう一度お試しください。" },
  REQUEST_INVALID_CLIENT_REQUEST_ID: {
    title: "このアプリの版では、PCに依頼を送れません。",
    description: "アプリを新しい版にしてからお試しください。",
  },
};

const fallback: ErrorText = { title: "うまくいきませんでした。", description: "もう一度お試しください。" };

type AppErrorFields = { code: unknown; currentState: unknown };

// value が中核の AppError の形（code と currentState を持つオブジェクト）なら、その2つを返す
function fieldsOf(value: unknown): AppErrorFields | undefined {
  if (typeof value !== "object" || value === null) {
    return undefined;
  }
  return {
    code: "code" in value ? value.code : undefined,
    currentState: "currentState" in value ? value.currentState : undefined,
  };
}

// 中核の AppError の中身。PC の Wails は error.cause に JSON を渡すが、Android の Wails（v3.1.0）は error.cause を渡さず、
// 中核の誤りの文（AppError の JSON）を error.message の末尾に付けるだけなので、そこから読む（#318）
function appErrorFields(error: unknown): AppErrorFields | undefined {
  if (!(error instanceof Error)) {
    return undefined;
  }
  if (typeof error.cause === "object" && error.cause !== null) {
    return fieldsOf(error.cause);
  }
  const json = /\{[^{}]*\}$/u.exec(error.message)?.[0];
  if (json === undefined) {
    return undefined;
  }
  try {
    return fieldsOf(JSON.parse(json));
  } catch {
    return undefined;
  }
}

// 中核が返した AppError の今の状態（currentState。PC が STATE_CONFLICT で断ったとき）を返す。無ければ undefined
export function errorCurrentState(error: unknown): string | undefined {
  const currentState = appErrorFields(error)?.currentState;
  return typeof currentState === "string" ? currentState : undefined;
}

// 中核の AppError のコードを返す。コードが無ければ undefined
export function errorCode(error: unknown): string | undefined {
  const code = appErrorFields(error)?.code;
  return typeof code === "string" ? code : undefined;
}

export function errorMessage(error: unknown): ErrorText {
  const code = errorCode(error);
  return (code === undefined ? undefined : messages[code]) ?? fallback;
}
