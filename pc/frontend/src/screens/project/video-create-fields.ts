import type {
  AgentConnectionResponse,
  AppSettingResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { toConnectionState } from "../../agent-connection";
import { agents, isAgent } from "../../agents";
import type { Agent } from "../../agents";
import { errorCode, errorMessage } from "../../error-messages";
import type { TemplateKind } from "../templates/template-fields";

// 動画を作るモーダルで使う、選択肢・初めの値・入力検査・誤りの振り分け・送られる文の例

// 作成の AI の型は agents.ts に置き、このモーダルの部品はここから使う
export type { Agent } from "../../agents";

// 作成の AI の初めの選択は設定の既定にする。保存していなければ Claude Code（data.md の app_settings.default_agent）
export function initialAgent(settings: readonly AppSettingResponse[]): Agent {
  const value = settings.find((s) => s.key === "default_agent")?.value;
  return isAgent(value) ? value : "claude_code";
}

// つながっていない AI に添える文（ui.md の「つながっていないAIには「つながっていません（待ちに入ります）」と示す」）
export const disconnectedAgentText = "つながっていません（待ちに入ります）";

// 作成の AI の選択肢。つながっていない（つないでいる途中を含む）AI には、名前の下に disconnectedAgentText を添える。
// 作成キューの「AIを変える」と同じく選ぶことはでき、つながりを読めていない AI には何も添えない
export function agentChoices(connections: readonly AgentConnectionResponse[]) {
  return agents.map((agent) => {
    const found = connections.find((c) => c.agent === agent.value);
    const disconnected = found !== undefined && toConnectionState(found.state) !== "connected";
    return { value: agent.value, label: agent.label, description: disconnected ? disconnectedAgentText : undefined };
  });
}

// 選べるテンプレートは、その種類（元の動画用か派生用）の保存済みだけ（下書きは保存するまで作るときの選択肢に出さない。basic-design 5.5）
export function savedTemplates(templates: readonly TemplateResponse[], kind: TemplateKind): TemplateResponse[] {
  return templates.filter((t) => t.kind === kind && t.state === "saved");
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
  REQUEST_INVALID_MODEL: "model",
} as const;

export type VideoCreateField = (typeof fieldCodes)[keyof typeof fieldCodes];

// 誤りを、入力欄の下に出すもの（codes にあるコード）と Banner に出すものに分けた結果
export type SplitError<F> = {
  field: F | undefined;
  fieldText: string | undefined;
  bannerText: { title: string; description: string } | null;
};

// 誤りの文を、codes で欄に結ぶコードなら入力欄の下に出すものに、ほかは Banner に出すものに分ける
export function splitFieldError<F>(error: unknown, codes: Readonly<Record<string, F>>): SplitError<F> {
  if (error === null) {
    return { field: undefined, fieldText: undefined, bannerText: null };
  }
  const code = errorCode(error);
  const text = errorMessage(error);
  if (code !== undefined && Object.hasOwn(codes, code)) {
    return { field: codes[code], fieldText: `${text.title}${text.description}`, bannerText: null };
  }
  return { field: undefined, fieldText: undefined, bannerText: text };
}

// 誤りの文を、入力欄の下に出すもの（題・解説する内容・テンプレート・作成の AI・モデル）と Banner に出すものに分ける
export function splitVideoCreateError(error: unknown): SplitError<VideoCreateField> {
  return splitFieldError(error, fieldCodes);
}

// 開いたときに最初の欄へフォーカスを移す。モーダルはテンプレートと設定を読み込んでから欄を出すので、読み込み済みなら閉じた dialog の中に、
// 読み込みを待ったなら開いた dialog の中に欄が付く。閉じた dialog の中の欄はまだフォーカスできないので、autofocus を付けて
// showModal に移させる。開いた dialog の中ならここで移す。ref の関数から呼ぶ
export function focusWhenOpen(element: HTMLElement): void {
  if (element.closest("dialog")?.open === true) {
    element.focus();
  } else {
    element.setAttribute("autofocus", "");
  }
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
