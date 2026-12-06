import { errorCode, errorMessage, errorReason } from "../../error-messages";

// プロジェクトを作る・直すのモーダルで使う、名前と説明の欄の検査と誤りの振り分け

// fieldCodes は、欄の下に出す誤りのコードと、その欄
const fieldCodes = {
  PROJECT_INVALID_NAME: "name",
  PROJECT_INVALID_DESCRIPTION: "description",
  PROJECT_INVALID_DEFAULT_ROOT_TEMPLATE_ID: "defaultRootTemplate",
  PROJECT_INVALID_DEFAULT_DERIVE_TEMPLATE_ID: "defaultDeriveTemplate",
  PROJECT_INVALID_VOICE: "voice",
} as const;

export type ProjectField = (typeof fieldCodes)[keyof typeof fieldCodes];

// ProjectFormValues は、作る・直すのモーダルで送る値。既定のテンプレートの空は選んでいない。
// voice は作るときだけ選ぶ声の参照で、空は既定の声（直すときは使わない）
export type ProjectFormValues = {
  name: string;
  description: string;
  defaultRootTemplateId: string;
  defaultDeriveTemplateId: string;
  voice: string;
};

// emptyFormValues は、作るモーダルを開いたときの欄の値
export const emptyFormValues: ProjectFormValues = {
  name: "",
  description: "",
  defaultRootTemplateId: "",
  defaultDeriveTemplateId: "",
  voice: "",
};

// templateIdOrNull は、選んでいない（空の）既定のテンプレートを、中核に送る null にする
export function templateIdOrNull(id: string): string | null {
  return id === "" ? null : id;
}

// voiceOrNull は、既定の声（空）を、中核に送る null にする。中核は null なら既定の声で作る
export function voiceOrNull(voice: string): string | null {
  return voice === "" ? null : voice;
}
const maxNameLength = 100;
// 送る前の検査に落ちたときに名前の欄の下に出す文
export const nameRuleText = "名前を入れてください。前後の空白を除いて、1文字以上100文字以下で入れられます。";

// 名前の入力検査（ui.md）。前後の空白を除いて1文字以上100文字以下。中核でも同じ検査をする
export function nameIsValid(name: string): boolean {
  // 中核と同じく、文字を Unicode の符号位置で数える
  const length = Array.from(name.trim()).length;
  return length >= 1 && length <= maxNameLength;
}

function isFieldCode(code: string | undefined): code is keyof typeof fieldCodes {
  return code !== undefined && Object.hasOwn(fieldCodes, code);
}

// 誤りの文を、入力欄の下に出すもの（名前・説明・既定のテンプレート）と Banner に出すものに分ける
export function splitProjectError(error: unknown): {
  field: ProjectField | undefined;
  fieldText: string | undefined;
  bannerText: { title: string; description: string } | null;
} {
  if (error === null) {
    return { field: undefined, fieldText: undefined, bannerText: null };
  }
  const code = errorCode(error);
  const text = errorMessage(error);
  if (isFieldCode(code)) {
    return { field: fieldCodes[code], fieldText: `${text.title}${text.description}`, bannerText: null };
  }
  const reason = errorReason(error);
  return {
    field: undefined,
    fieldText: undefined,
    bannerText: reason === undefined ? text : { title: text.title, description: `${text.description}（${reason}）` },
  };
}
