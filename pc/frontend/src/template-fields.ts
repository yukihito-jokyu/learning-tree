import { codeMessage } from "./error-messages";

// テンプレートの一覧と作る画面で使う、種類・差し込む項目・送られる文の例・送る前の確かめ

export type TemplateKind = "root" | "derive";

export const templateKinds: ReadonlyArray<{ value: TemplateKind; label: string }> = [
  { value: "root", label: "元の動画用" },
  { value: "derive", label: "派生用" },
];

type Placeholder = {
  name: string;
  // 送られる文の例で置き換える値
  example: string;
  // 必ず入れる項目か（設計書の「テンプレートを作る・直す・複製する・削除する」）
  required: boolean;
};

// 種類ごとの差し込める項目。中核（domain/template）の一覧と同じにする。保存の検査は中核が行う
export const placeholders: Record<TemplateKind, readonly Placeholder[]> = {
  root: [
    { name: "動画の題", example: "行列の固有値", required: true },
    { name: "解説する内容", example: "固有値と固有ベクトルの意味を、2行2列の例で説明する", required: true },
    { name: "前の回の題", example: "行列の積", required: false },
    { name: "長さ", example: "3分", required: false },
    { name: "声", example: "voicevox:3", required: false },
    { name: "プロジェクト名", example: "線形代数", required: false },
  ],
  derive: [
    { name: "元の動画の題", example: "行列の固有値", required: true },
    { name: "時刻", example: "1:23", required: true },
    { name: "用語", example: "固有ベクトル", required: true },
    { name: "字幕", example: "固有ベクトルは、行列をかけても向きが変わらないベクトルです。", required: false },
    { name: "前後の字幕", example: "では、固有値を求めてみましょう。", required: false },
    { name: "長さ", example: "1分", required: false },
    { name: "声", example: "voicevox:3", required: false },
    { name: "プロジェクト名", example: "線形代数", required: false },
  ],
};

const maxNameLength = 100;
const maxDescriptionLength = 1000;
const maxLengthLabelLength = 100;
const maxBodyLength = 4000;

// 中核と同じく、文字を Unicode の符号位置で数える
function countChars(text: string): number {
  return Array.from(text).length;
}

// 名前の入力検査（ui.md の「必ず入れる項目がそろうまで保存できない」）。前後の空白を除いて1文字以上100文字以下
function templateNameIsValid(name: string): boolean {
  const length = countChars(name.trim());
  return length >= 1 && length <= maxNameLength;
}

export type TemplateField = "name" | "description" | "lengthLabel" | "body";

// 欄の並び。誤りが2つ以上あるときは、この順で最初の欄へ戻す
export const templateFields: readonly TemplateField[] = ["name", "description", "lengthLabel", "body"];

const nameRuleText = "名前を入れてください。前後の空白を除いて、1文字以上100文字以下で入れられます。";

// 文字数の誤りは、中核が返すときと同じ文にする（template-errors.ts の splitTemplateError と同じ形）
function ruleText(code: string): string {
  const text = codeMessage(code);
  return `${text.title}${text.description}`;
}

// 送る前に名前と文字数を確かめ、誤りのある欄の文を返す。中核でも同じ検査をする。数え方も中核と同じく、名前・説明・長さは
// 前後の空白を除いて数え、指示文は書いたまま数える。op=create の後に op=save_draft が文字数で落ちて、名前の無い下書きが
// 残らないようにする
export function checkTemplateFields(input: Record<TemplateField, string>): Partial<Record<TemplateField, string>> {
  return {
    ...(templateNameIsValid(input.name) ? {} : { name: nameRuleText }),
    ...(countChars(input.description.trim()) <= maxDescriptionLength
      ? {}
      : { description: ruleText("TEMPLATE_INVALID_DESCRIPTION") }),
    ...(countChars(input.lengthLabel.trim()) <= maxLengthLabelLength
      ? {}
      : { lengthLabel: ruleText("TEMPLATE_INVALID_LENGTH_LABEL") }),
    ...(countChars(input.body) <= maxBodyLength ? {} : { body: ruleText("TEMPLATE_INVALID_BODY") }),
  };
}

// 送られる文の例。差し込める項目を例の値に置き換え、差し込めない名前はそのまま残す。長さは入れた文字があればそれにする
export function previewBody(kind: TemplateKind, body: string, lengthLabel: string): string {
  return body.replaceAll(/\{([^{}]+)\}/gu, (whole, name: string) => {
    if (name === "長さ" && lengthLabel.trim() !== "") {
      return lengthLabel.trim();
    }
    return placeholders[kind].find((p) => p.name === name)?.example ?? whole;
  });
}
