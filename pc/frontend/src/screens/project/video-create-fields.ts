import type {
  AppSettingResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";

// 動画を作るモーダルで使う、選択肢・初めの値・入力検査・誤りの振り分け・送られる文の例

export type Agent = "claude_code" | "codex";

// 作成の AI の選択肢（ui.md の「どちらも作成のAI（Claude Code・Codex）を選ぶ」）
export const agents: ReadonlyArray<{ value: Agent; label: string }> = [
  { value: "claude_code", label: "Claude Code" },
  { value: "codex", label: "Codex" },
];

function isAgent(value: string | undefined): value is Agent {
  return agents.some((agent) => agent.value === value);
}

// 作成の AI の初めの選択は設定の既定にする。保存していなければ Claude Code（data.md の app_settings.default_agent）
export function initialAgent(settings: readonly AppSettingResponse[]): Agent {
  const value = settings.find((s) => s.key === "default_agent")?.value;
  return isAgent(value) ? value : "claude_code";
}

// 選べるテンプレートは、元の動画用の保存済みだけ（下書きは保存するまで作るときの選択肢に出さない。basic-design 5.5）
export function rootTemplates(templates: readonly TemplateResponse[]): TemplateResponse[] {
  return templates.filter((t) => t.kind === "root" && t.state === "saved");
}

// テンプレートの初めの選択はプロジェクトの既定にする（ui.md）。既定が無いか選べなければ、選べるものの最初の1つ
export function initialTemplateId(choices: readonly TemplateResponse[], defaultId: string | null): string {
  return choices.find((t) => t.id === defaultId)?.id ?? choices[0]?.id ?? "";
}

export function templateLabel(t: TemplateResponse): string {
  return t.lengthLabel === "" ? t.name : `${t.name}（${t.lengthLabel}）`;
}

// 題の入力検査（ui.md の「題が空なら「題を入れてください」と示し、送らない」）。文字数の上限は中核が確かめる
export function titleIsEmpty(title: string): boolean {
  return title.trim() === "";
}

export const titleEmptyText = "題を入れてください。";

// fieldCodes は、欄の下に出す誤りのコードと、その欄
const fieldCodes = {
  VIDEO_INVALID_TITLE: "title",
  REQUEST_INVALID_DESCRIPTION: "description",
  REQUEST_INVALID_TEMPLATE_ID: "template",
  REQUEST_INVALID_AGENT: "agent",
} as const;

export type VideoCreateField = (typeof fieldCodes)[keyof typeof fieldCodes];

function isFieldCode(code: string | undefined): code is keyof typeof fieldCodes {
  return code !== undefined && Object.hasOwn(fieldCodes, code);
}

// 誤りの文を、入力欄の下に出すもの（題・解説する内容・テンプレート・作成の AI）と Banner に出すものに分ける
export function splitVideoCreateError(error: unknown): {
  field: VideoCreateField | undefined;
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
  return { field: undefined, fieldText: undefined, bannerText: text };
}

// 送られる文の例の1切れ。value は差し込む項目を置き換えた値、pending は頼んだときに中核が入れる {名前}。
// at は指示文の中の切れの始まりの位置
export type PreviewPart = { kind: "text" | "value" | "pending"; text: string; at: number };

// 送られる文の例（ui.md）。入れた題・解説する内容と、テンプレートの長さ・プロジェクト名を差し込む。
// 前の回の題と声は、頼んだときに中核が記録から入れるので、{名前} のまま示す
export function previewParts(body: string, values: Record<string, string>): PreviewPart[] {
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
      const value = values[name];
      return value === undefined
        ? { kind: "pending", text: piece, at: start }
        : { kind: "value", text: value, at: start };
    });
}
