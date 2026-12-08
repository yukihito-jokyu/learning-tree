import { codeMessage } from "../../error-messages";

// テンプレートの画面と作るモーダルで使う、種類・差し込む項目・送られる文の例・送る前の確かめ

export type TemplateKind = "root" | "derive";

// 並びはデザインの Templates.dc.html どおり派生用を先にする。最初のものを、種類を選んでいないときに出す
export const templateKinds = [
  { value: "derive", label: "派生用" },
  { value: "root", label: "元の動画用" },
] as const satisfies ReadonlyArray<{ value: TemplateKind; label: string }>;

export function isTemplateKind(value: unknown): value is TemplateKind {
  return templateKinds.some((kind) => kind.value === value);
}

type Placeholder = {
  name: string;
  // 何が入るか（features.md の「作成の AI に送る文を作る」）
  description: string;
  // 送られる文の例で置き換える値
  example: string;
  // 必ず入れる項目か（設計書の「テンプレートを作る・直す・複製する・削除する」）
  required: boolean;
};

// 種類ごとの差し込める項目。中核（domain/template）の一覧と同じにする。保存の検査は中核が行う
export const placeholders: Record<TemplateKind, readonly Placeholder[]> = {
  root: [
    { name: "動画の題", description: "「動画を作る」で入れた題", example: "行列の固有値", required: true },
    {
      name: "解説する内容",
      description: "「動画を作る」の「解説する内容」に入れた文",
      example: "固有値と固有ベクトルの意味を、2行2列の例で説明する",
      required: true,
    },
    { name: "前の回の題", description: "プロジェクトで1つ前の元の動画の題", example: "行列の積", required: false },
    { name: "長さ", description: "このテンプレートの「長さ」", example: "3分", required: false },
    { name: "声", description: "プロジェクトで選んだ声", example: "voicevox:3", required: false },
    { name: "プロジェクト名", description: "動画を入れるプロジェクトの名前", example: "線形代数", required: false },
  ],
  derive: [
    { name: "元の動画の題", description: "切り出し元の動画の題", example: "行列の固有値", required: true },
    { name: "時刻", description: "切り出した時刻（分:秒）", example: "01:23", required: true },
    { name: "用語", description: "「ここから切り出す」で入れた用語", example: "固有ベクトル", required: true },
    {
      name: "字幕",
      description: "その時刻に流れていた字幕の文",
      example: "固有ベクトルは、行列をかけても向きが変わらないベクトルです。",
      required: false,
    },
    {
      name: "前後の字幕",
      description: "時刻の前後30秒に始まる字幕の文",
      example: "では、固有値を求めてみましょう。",
      required: false,
    },
    { name: "長さ", description: "このテンプレートの「長さ」", example: "1分", required: false },
    { name: "声", description: "プロジェクトで選んだ声", example: "voicevox:3", required: false },
    { name: "プロジェクト名", description: "動画が入っているプロジェクトの名前", example: "線形代数", required: false },
  ],
};

// 説明と指示文の欄に出す入力例（デザインの Templates.dc.html の書き方）。指示文の例は、その種類の必ず入れる項目を使う
export const fieldExamples: Record<TemplateKind, { description: string; body: string }> = {
  derive: {
    description: "例：切り出した用語だけを短く解説する",
    body: "例：「{元の動画の題}」の {時刻} に出てくる「{用語}」を解説してください。",
  },
  root: {
    description: "例：1つのことだけを短く解説する",
    body: "例：「{動画の題}」を解説してください。内容は {解説する内容} です。",
  },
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

// 指示文の中の差し込む項目（{名前}）。中核（domain/template）の placeholderPattern と同じにする
const placeholderPattern = /\{([^{}]+)\}/gu;

// 指示文に書いた差し込む項目の名前を、書いた順に重ねずに返す
function usedNames(body: string): string[] {
  return [...new Set(Array.from(body.matchAll(placeholderPattern), (match) => match[1] ?? ""))];
}

export type PlaceholderCheck = {
  // 指示文に入っている差し込める名前
  used: ReadonlySet<string>;
  // 入っていない、必ず入れる名前
  missing: readonly string[];
  // 差し込めない名前（書いた順）
  unknown: readonly string[];
};

// 差し込む項目を確かめる（ui.md の「必ず入れる項目がそろうまで保存できない。差し込めない名前は名前を示す」）。保存の検査は中核も行う
export function checkPlaceholders(kind: TemplateKind, body: string): PlaceholderCheck {
  const names = usedNames(body);
  const known = new Set(placeholders[kind].map((p) => p.name));
  const used = new Set(names.filter((name) => known.has(name)));
  return {
    used,
    missing: placeholders[kind].filter((p) => p.required && !used.has(p.name)).map((p) => p.name),
    unknown: names.filter((name) => !known.has(name)),
  };
}

// 送られる文の例の1切れ。text はそのままの文、value は差し込む項目を置き換えた例の値、unknown は差し込めない {名前}。
// at は指示文の中の切れの始まりの位置
export type PreviewPart = { kind: "text" | "value" | "unknown"; text: string; at: number };

// 差し込む項目の例の値。長さは入れた文字があればそれにする
export function placeholderExample(kind: TemplateKind, name: string, lengthLabel: string): string | undefined {
  if (name === "長さ" && lengthLabel.trim() !== "") {
    return lengthLabel.trim();
  }
  return placeholders[kind].find((p) => p.name === name)?.example;
}

// 送られる文の例。差し込める項目を例の値に置き換え、差し込めない名前はそのまま残して印を付ける
export function previewParts(kind: TemplateKind, body: string, lengthLabel: string): PreviewPart[] {
  let at = 0;
  return body
    .split(/(\{[^{}]+\})/u)
    .filter((piece) => piece !== "")
    .map((piece) => {
      const start = at;
      at += piece.length;
      const name = /^\{([^{}]+)\}$/u.exec(piece)?.[1];
      if (name === undefined) {
        return { kind: "text", text: piece, at: start };
      }
      const example = placeholderExample(kind, name, lengthLabel);
      return example === undefined
        ? { kind: "unknown", text: piece, at: start }
        : { kind: "value", text: example, at: start };
    });
}

// 送られる文の例が、どの動画で作った場合かの文
export function previewSource(kind: TemplateKind): string {
  const example = (name: string) => placeholderExample(kind, name, "") ?? "";
  return kind === "root"
    ? `「${example("動画の題")}」を作った場合`
    : `「${example("元の動画の題")}」の ${example("時刻")}「${example("用語")}」で作った場合`;
}
