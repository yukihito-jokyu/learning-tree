import type {
  AgentModelResponse,
  AppSettingResponse,
} from "../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 作成の AI のモデルの選択肢と示し方（common.md の判断「作成のAIのモデルは依頼ごとに選び、つないだときに読んだ…」）。
// 依頼の画面と設定で使う。つながりが持つ一覧と作成キューの示し方は agent-connection.ts

// ModelChoice は、モデルの欄の選択肢の1つ。value の空は「指定しない（AIの既定）」
export type ModelChoice = { value: string; label: string };

export const unspecifiedModelLabel = "指定しない（AIの既定）";

// agent の既定のモデルの設定の名前（data.md の app_settings.default_model_claude_code・default_model_codex）
export function defaultModelKey(agent: string): string {
  return `default_model_${agent}`;
}

// 設定に保存した agent の既定のモデル。保存していないか空の文字列なら空（指定しない）
export function defaultModel(settings: readonly AppSettingResponse[], agent: string): string {
  return settings.find((s) => s.key === defaultModelKey(agent))?.value ?? "";
}

// 依頼の画面のモデルの選択肢。「指定しない（AIの既定）」と今の一覧の表示名。一覧が空なら、指定しないと
// 設定の既定のモデル（表示名が無いので値）だけにする（ui.md の「動画を作る・ここから切り出す」）
export function requestModelChoices(models: readonly AgentModelResponse[], fallback: string): ModelChoice[] {
  const unspecified = { value: "", label: unspecifiedModelLabel };
  if (models.length > 0) {
    return [unspecified, ...models.map((m) => ({ value: m.value, label: m.name }))];
  }
  return fallback === "" ? [unspecified] : [unspecified, { value: fallback, label: fallback }];
}

// 設定の既定のモデルの選択肢。「指定しない（AIの既定）」と今の一覧の表示名。保存した値が一覧に無ければ
// （一覧が空のときも）、保存した値を示すために値のまま足す
export function settingModelChoices(models: readonly AgentModelResponse[], saved: string): ModelChoice[] {
  const choices = [
    { value: "", label: unspecifiedModelLabel },
    ...models.map((m) => ({ value: m.value, label: m.name })),
  ];
  return saved === "" || choices.some((c) => c.value === saved)
    ? choices
    : [...choices, { value: saved, label: saved }];
}

// 選んでいる値が選択肢に無ければ（一覧が変わった）、指定しないにする
export function chosenModel(choices: readonly ModelChoice[], value: string): string {
  return choices.some((c) => c.value === value) ? value : "";
}
