import { errorCode, errorMessage, errorReason } from "../../error-messages";

// プロジェクトを作る・直すのモーダルで使う、名前と説明の欄の検査と誤りの振り分け

const invalidNameCode = "PROJECT_INVALID_NAME";
const invalidDescriptionCode = "PROJECT_INVALID_DESCRIPTION";
const maxNameLength = 100;
// 送る前の検査に落ちたときに名前の欄の下に出す文
export const nameRuleText = "名前を入れてください。前後の空白を除いて、1文字以上100文字以下で入れられます。";

// 名前の入力検査（ui.md）。前後の空白を除いて1文字以上100文字以下。中核でも同じ検査をする
export function nameIsValid(name: string): boolean {
  // 中核と同じく、文字を Unicode の符号位置で数える
  const length = Array.from(name.trim()).length;
  return length >= 1 && length <= maxNameLength;
}

// 誤りの文を、入力欄の下に出すもの（名前・説明）と Banner に出すものに分ける
export function splitProjectError(error: unknown) {
  if (error === null) {
    return { nameError: undefined, descriptionError: undefined, bannerText: null };
  }
  const code = errorCode(error);
  const text = errorMessage(error);
  const fieldText = `${text.title}${text.description}`;
  if (code === invalidNameCode) {
    return { nameError: fieldText, descriptionError: undefined, bannerText: null };
  }
  if (code === invalidDescriptionCode) {
    return { nameError: undefined, descriptionError: fieldText, bannerText: null };
  }
  const reason = errorReason(error);
  return {
    nameError: undefined,
    descriptionError: undefined,
    bannerText: reason === undefined ? text : { title: text.title, description: `${text.description}（${reason}）` },
  };
}
