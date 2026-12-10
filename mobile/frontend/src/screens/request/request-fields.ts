import type {
  ProjectResponse,
  TemplateResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

// 頼む画面の種類と、テンプレートの初めの選択と、client_request_id

export type RequestKind = "root" | "derive";

// テンプレートの初めの選択。PC の頼むモーダル（pc/frontend の video-create-fields.ts の initialTemplateId）と同じく、
// プロジェクトの既定、無いか一覧に無ければ先頭。isDefault は「どれかのプロジェクトの既定か」なので使わない
export function initialTemplateId(
  templates: readonly TemplateResponse[],
  project: ProjectResponse | undefined,
  kind: RequestKind,
): string {
  const preferred = kind === "root" ? project?.defaultRootTemplateId : project?.defaultDeriveTemplateId;
  const chosen = templates.find((t) => t.id === preferred) ?? templates.at(0);
  return chosen?.id ?? "";
}

const uuidBytes = 16;
const hexBase = 16;
const hexDigits = 2;
// 版の4を置く byte（7番目）と、変種の 10xx を置く byte（9番目）
const versionByte = 6;
const variantByte = 8;
// 版の byte は上の4ビットを 0100 に、変種の byte は上の2ビットを 10 にする（下のビットは乱数のまま）
const versionHigh = 0x40;
const variantHigh = 0x80;
const lowNibble = 16;
const lowSixBits = 64;

// client_request_id にする UUID（v4）。crypto.randomUUID は安全な文脈（https）でしか使えないので、getRandomValues から作る。
// ビットの演算は使わず、剰余と足し算で版と変種を置く
export function newClientRequestId(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(uuidBytes));
  bytes[versionByte] = ((bytes[versionByte] ?? 0) % lowNibble) + versionHigh;
  bytes[variantByte] = ((bytes[variantByte] ?? 0) % lowSixBits) + variantHigh;
  const hex = Array.from(bytes, (b) => b.toString(hexBase).padStart(hexDigits, "0")).join("");
  return hex.replace(/^(.{8})(.{4})(.{4})(.{4})(.{12})$/u, "$1-$2-$3-$4-$5");
}
