import { pairingCodeMessages } from "./pairing-code-error-messages";
import { publicationMessages } from "./publication-error-messages";
import { youTubeMessages } from "./youtube-error-messages";

export type ErrorText = { title: string; description: string };

const messages: Record<string, ErrorText> = {
  AGENT_CONNECTION_INVALID_AGENT: {
    title: "この作成の AI にはつなげません。",
    description: "Claude Code か Codex を選んでください。",
  },
  APP_SETTING_INVALID_KEY: {
    title: "この設定はまだ保存できません。",
    description: "アプリを新しい版にしてからお試しください。",
  },
  APP_SETTING_INVALID_VALUE: {
    title: "このフォルダは使えません。",
    description: "書き込める既存のフォルダを選び直してください。",
  },
  PROJECT_INVALID_NAME: {
    title: "名前が正しくありません。",
    description: "前後の空白を除いて、1文字以上100文字以下で入れてください。",
  },
  PROJECT_INVALID_DESCRIPTION: {
    title: "説明が長すぎます。",
    description: "1000文字以下にしてください。",
  },
  PROJECT_INVALID_DEFAULT_ROOT_TEMPLATE_ID: {
    title: "このテンプレートは元の動画の既定にできません。",
    description: "保存した元の動画用のテンプレートを選び直してください。",
  },
  PROJECT_INVALID_DEFAULT_DERIVE_TEMPLATE_ID: {
    title: "このテンプレートは派生の既定にできません。",
    description: "保存した派生用のテンプレートを選び直してください。",
  },
  PROJECT_INVALID_VOICE: {
    title: "この声は選べません。",
    description: "登録した声か、VOICEVOX にある話者を選び直してください。",
  },
  PROJECT_INVALID_PROJECT_ID: {
    title: "プロジェクトが見つかりませんでした。",
    description: "プロジェクトの一覧から選び直してください。",
  },
  PROJECT_NOT_FOUND: {
    title: "プロジェクトが見つかりませんでした。",
    description: "プロジェクトの一覧から選び直してください。",
  },
  TEMPLATE_INVALID_NAME: {
    title: "名前が正しくありません。",
    description: "前後の空白を除いて、1文字以上100文字以下で入れてください。",
  },
  TEMPLATE_INVALID_DESCRIPTION: { title: "説明が長すぎます。", description: "1000文字以下にしてください。" },
  TEMPLATE_INVALID_LENGTH_LABEL: { title: "長さが長すぎます。", description: "100文字以下にしてください。" },
  TEMPLATE_INVALID_BODY: { title: "指示文が長すぎます。", description: "4000文字以下にしてください。" },
  TEMPLATE_INVALID_KIND: { title: "種類が正しくありません。", description: "元の動画用か派生用を選んでください。" },
  TEMPLATE_INVALID_TEMPLATE_ID: {
    title: "テンプレートが見つかりませんでした。",
    description: "テンプレートの一覧から作り直してください。",
  },
  TEMPLATE_NOT_FOUND: {
    title: "テンプレートが見つかりませんでした。",
    description: "テンプレートの一覧から作り直してください。",
  },
  VIDEO_INVALID_TITLE: {
    title: "題が正しくありません。",
    description: "前後の空白を除いて、1文字以上100文字以下で入れてください。",
  },
  VIDEO_INVALID_TERM: {
    title: "用語が正しくありません。",
    description: "前後の空白を除いて、1文字以上100文字以下で入れてください。",
  },
  VIDEO_INVALID_CUT_TIME_MS: {
    title: "時刻が動画の長さの外です。",
    description: "0:00 から、切り出し元の長さより前の時刻を入れてください。",
  },
  VIDEO_INVALID_PARENT_VIDEO_ID: {
    title: "切り出し元の動画が見つかりませんでした。",
    description: "閉じて、マップから選び直してください。",
  },
  // 失敗した派生の作成をもう一度試すときに、切り出し元か作る動画が削除されていた。削除した派生を元に戻すときに、
  // 切り出し元がまだ削除されていたときも同じ文にする
  PARENT_DELETED: {
    title: "切り出し元の動画が削除されています。",
    description: "削除した動画を元に戻してから、もう一度お試しください。",
  },
  // 削除した動画を元に戻すときのまとまりの ID の形の誤り。画面は一覧の ID を送るので、まとまりが無いときと同じ文にする
  VIDEO_INVALID_DELETE_GROUP_ID: {
    title: "元に戻す動画が見つかりませんでした。",
    description: "もう元に戻したか、30日を過ぎて消えたかもしれません。マップを確かめてください。",
  },
  // 削除から30日を過ぎて元に戻せない（ui.md の「動画のメニュー」の「EXPIREDは「30日を過ぎたため戻せません」と示す」）
  EXPIRED: {
    title: "30日を過ぎたため戻せません。",
    description: "削除から30日を過ぎた動画は、元に戻せずに消えます。",
  },
  // 切り出し元を付け替えるときに、付け替え先が自分か自分の派生だった（ui.md の「動画のメニュー」の CYCLE の文）
  CYCLE: {
    title: "自分の派生には付け替えられません。",
    description: "自分と自分の派生のほかの動画を選んでください。",
  },
  COLLAPSED_BRANCH_INVALID_VIDEO_ID: {
    title: "元の動画には閉じる枝がありません。",
    description: "派生の切り出し点の下の印から閉じてください。",
  },
  VIDEO_NOT_FOUND: {
    title: "動画が見つかりませんでした。",
    description: "削除されたかもしれません。閉じて、マップを確かめてください。",
  },
  REQUEST_INVALID_DESCRIPTION: { title: "解説する内容が長すぎます。", description: "4000文字以下にしてください。" },
  REQUEST_INVALID_TEMPLATE_ID: {
    title: "このテンプレートは使えません。",
    description: "保存した、この種類のテンプレートを選び直してください。",
  },
  REQUEST_INVALID_AGENT: {
    title: "作成のAIが正しくありません。",
    description: "Claude Code か Codex を選んでください。",
  },
  // ui.md の「動画を作る・ここから切り出す」の「モデルの欄に「選んだモデルが使えません」と示し、閉じない」
  REQUEST_INVALID_MODEL: { title: "選んだモデルが使えません。", description: "" },
  REQUEST_INVALID_REQUEST_ID: {
    title: "依頼が見つかりませんでした。",
    description: "作成キューの一覧から選び直してください。",
  },
  REQUEST_NOT_FOUND: {
    title: "依頼が見つかりませんでした。",
    description: "作成キューの一覧から選び直してください。",
  },
  REQUEST_INVALID_DIRECTION: {
    title: "順番を動かす向きが正しくありません。",
    description: "アプリを新しい版にしてからお試しください。",
  },
  REQUEST_INVALID_INSTRUCTION: {
    title: "指示文が正しくありません。",
    description: "前後の空白を除いて、1文字以上4000文字以下で入れてください。",
  },
  REQUEST_INVALID_FORMATS: {
    title: "書き出す形式が正しくありません。",
    description: "形式を1つ以上選んでください。",
  },
  REQUEST_INVALID_KIND: {
    title: "この種類の依頼はまだ作れません。",
    description: "アプリを新しい版にしてからお試しください。",
  },
  TEMPLATE_IS_DEFAULT: {
    title: "既定のテンプレートは削除できません。",
    description: "先に別のテンプレートを既定にしてから、削除してください。",
  },
  VOICE_INVALID_RECORDING: {
    title: "この録音は使えません。",
    description: "音声の入った 20MiB までの録音にするか、録り直してください。",
  },
  VOICE_INVALID_EXT: {
    title: "この形式のファイルは使えません。",
    description: "WAV・MP3・M4A・AAC・OGG・WebM・MP4 の音声のファイルを選んでください。",
  },
  FFMPEG_NOT_READY: {
    title: "録音を確かめる FFmpeg を使えません。",
    description:
      "FFmpeg を入れてから、もう一度お試しください。入れてあるときは、ターミナルが開くかを確かめてください。",
  },
  VOICE_INVALID_SELECTION_ENGINE: {
    title: "このエンジンは選べません。",
    // 声を作れない PC で VoxCPM2・OmniVoice を断ったときにも出るので、エンジンの名前を並べない
    description: "このPCで使えるエンジンから選び直してください。",
  },
  VOICE_INVALID_SELECTION_VOICE: {
    title: "登録した声ではありません。",
    description: "録音から作った声の一覧から選び直してください。",
  },
  VOICE_INVALID_SELECTION_SPEAKER: {
    title: "この話者は VOICEVOX にありません。",
    description: "話者の一覧から選び直してください。",
  },
  VOICE_INVALID_SELECTION_VOICEVOX_URL: {
    title: "VOICEVOX の場所が正しくありません。",
    description: "このPCの http://127.0.0.1 か http://localhost の、ポートのある場所にしてください。",
  },
  VOICE_INVALID_TEXT: {
    title: "試しに読む文が正しくありません。",
    description: "1文字以上200文字以下にしてください。",
  },
  VOICE_REGISTRATION_INVALID_NAME: {
    title: "この名前は使えません。",
    description: "英数字・-・_ で 40 文字までの、まだ無い名前にしてください。",
  },
  VOICE_REGISTRATION_INVALID_TRANSCRIPT: {
    title: "話した内容が正しくありません。",
    description: "録音で話した言葉を、1文字以上500文字以下で書いてください。",
  },
  VOICE_REGISTRATION_INVALID_CONSENT: {
    title: "許可の確認がありません。",
    description: "自分の声か、本人から使う許可を得た声であることを確かめてください。",
  },
  // local-tts の出力の末尾は画面に出さない（中核が登録の行とログに残す）
  VOICE_ADD_FAILED: {
    title: "声を作れませんでした。",
    description: "入力はそのまま残しています。「使うエンジン」の準備の状態を確かめてから、もう一度お試しください。",
  },
  TTS_NOT_READY: {
    title: "local-tts がこの PC にまだ用意されていません。",
    description: "この画面を開き直して、上に出る理由を確かめてください。",
  },
  VOICEVOX_NOT_RUNNING: {
    title: "VOICEVOX が起動していません。",
    description: "このPCで VOICEVOX を起動してから、確かめ直してください。",
  },
  // 手直しの文が空か長すぎるか、直す場面や文が今の動画に無い
  VIDEO_INVALID_EDITS: {
    title: "直した文を保存できませんでした。",
    description: "空の文や、文字の区切りを変える直しは保存できません。直した文を確かめてください。",
  },
  // 画面は読んだ内容の版を送るので、ふつうは起きない
  VIDEO_INVALID_EXPECTED_CONTENT_REVISION: {
    title: "動画の内容を読めていません。",
    description: "閉じて、もう一度開いてください。",
  },
  MISSING_PLACEHOLDER: { title: "必ず入れる項目が足りません。", description: "「差し込む」で入れてください。" },
  UNKNOWN_PLACEHOLDER: {
    title: "差し込めない項目があります。",
    description: "差し込む項目の一覧にある名前に直すか、消してください。",
  },
  STATE_CONFLICT: {
    title: "今の状態ではこの操作はできません。",
    description: "一覧を読み直してから、もう一度お試しください。",
  },
  REVISION_CONFLICT: {
    title: "別の画面で変わりました。",
    description: "新しい内容を読み直しました。確かめてから、もう一度保存してください。",
  },
  FOLDER_FAILED: {
    title: "プロジェクトのフォルダを作れませんでした。",
    description: "作業フォルダに書き込めるかを確かめてから、もう一度お試しください。",
  },
  ...publicationMessages,
  ...youTubeMessages,
  ...pairingCodeMessages,
  SAVE_FAILED: { title: "保存できませんでした。", description: "もう一度お試しください。" },
  INTERNAL: { title: "読み込めませんでした。", description: "アプリを起動し直してください。" },
};

const fallback: ErrorText = { title: "うまくいきませんでした。", description: "もう一度お試しください。" };

// codeMessage は、エラーのコードに対応する文を返す。画面が送る前に見つけた誤りにも、中核と同じ文を出すのに使う
export function codeMessage(code: string): ErrorText {
  return messages[code] ?? fallback;
}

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

// errorCurrentState は、中核が返した AppError の今の状態（error.cause.currentState。STATE_CONFLICT）を返す。無ければ undefined
export function errorCurrentState(error: unknown): string | undefined {
  if (
    error instanceof Error &&
    typeof error.cause === "object" &&
    error.cause !== null &&
    "currentState" in error.cause
  ) {
    const { currentState } = error.cause;
    if (typeof currentState === "string") {
      return currentState;
    }
  }
  return undefined;
}

// errorNames は、中核が返した AppError の項目の名前の一覧（error.cause.names。MISSING_PLACEHOLDER・UNKNOWN_PLACEHOLDER）を返す。
// 無ければ空
export function errorNames(error: unknown): string[] {
  if (error instanceof Error && typeof error.cause === "object" && error.cause !== null && "names" in error.cause) {
    const { names } = error.cause;
    if (Array.isArray(names)) {
      return names.filter((name): name is string => typeof name === "string");
    }
  }
  return [];
}

// errorProjectNames は、中核が返した AppError のプロジェクトの名前の一覧（error.cause.projectNames。TEMPLATE_IS_DEFAULT の
// 既定にしているプロジェクト）を返す。無ければ空
export function errorProjectNames(error: unknown): string[] {
  if (
    error instanceof Error &&
    typeof error.cause === "object" &&
    error.cause !== null &&
    "projectNames" in error.cause
  ) {
    const { projectNames } = error.cause;
    if (Array.isArray(projectNames)) {
      return projectNames.filter((name): name is string => typeof name === "string");
    }
  }
  return [];
}

export function errorMessage(error: unknown): ErrorText {
  const code = errorCode(error);
  if (code === undefined) {
    return fallback;
  }
  return codeMessage(code);
}

// errorSeconds は、中核が返した AppError の測った長さ（error.cause.seconds。VOICE_INVALID_RECORDING のうち長さが範囲の外のとき）を
// 返す。無ければ undefined
export function errorSeconds(error: unknown): number | undefined {
  if (error instanceof Error && typeof error.cause === "object" && error.cause !== null && "seconds" in error.cause) {
    const { seconds } = error.cause;
    if (typeof seconds === "number") {
      return seconds;
    }
  }
  return undefined;
}
