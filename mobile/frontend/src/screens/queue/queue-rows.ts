import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

// キューの画面の行を作る（ui.md の「スマホアプリ キューと設定」の「作成中は段階と始まってからの時間、待ちと失敗」）。
// 部品はこの答えを見せるだけ

type BadgeKind = "default" | "warning" | "destructive";

type StateView = {
  label: string;
  badge: BadgeKind;
};

// 出す状態と札（PC の作成キューの画面と同じ名前）。完了は出さない（ui.md の項目に無い。人が決めた（2026-12-10、PR #276 の質問で答えた））
const stateViews: Record<string, StateView> = {
  running: { label: "作成中", badge: "warning" },
  canceling: { label: "取り消し中", badge: "default" },
  waiting: { label: "待ち", badge: "default" },
  failed: { label: "失敗", badge: "destructive" },
};

// 並べる順のまとまり（PC の作成キューの画面と同じく、作成中と取り消し中 → 待ち → 失敗）
const stateGroups: ReadonlyArray<readonly string[]> = [["running", "canceling"], ["waiting"], ["failed"]];

// 依頼の種類の名前（PC の作成キューの画面と同じ）
const kindLabels: Record<string, string> = {
  root_create: "元の動画",
  derive_create: "派生",
  export: "書き出し",
  youtube_upload: "YouTubeに上げる",
  youtube_update: "YouTubeの設定を変える",
  apply_fix: "声の作り直し",
  instruct_fix: "手直し",
};

// 段階の名前（PC の作成キューの画面と同じ）
const stageLabels: Record<string, string> = {
  script: "台本",
  voice: "声",
  export: "書き出し",
};

// 取り消せる状態（設計書の「依頼を取り消す」。取り消し中は止まるのを待つだけなので出さない。PC の画面と同じ）
const cancelableStates = new Set(["waiting", "running", "failed"]);

export type QueueRow = {
  id: string;
  // PC の状態の値（running・waiting など）
  state: string;
  // 題。動画が無い依頼（書き出しなど）は種類の名前にする
  title: string;
  // 題の下の補足。種類の名前で、作成中は段階と始まってからの時間を添える
  detail: string;
  status: { label: string; kind: BadgeKind };
  // 失敗の要約。無ければ空
  errorSummary: string;
  cancelable: boolean;
  retryable: boolean;
};

const msPerSecond = 1000;
const secondsPerMinute = 60;
const secondsPerHour = 3600;

// 始まってからの時間。1時間を超えたら時間と分、それまでは分と秒で示す（PC の作成キューの画面と同じ）。スマホと PC の時計の
// ずれで負になったら0にする
export function formatElapsed(ms: number): string {
  const seconds = Math.max(0, Math.floor(ms / msPerSecond));
  const hours = Math.floor(seconds / secondsPerHour);
  const minutes = Math.floor((seconds % secondsPerHour) / secondsPerMinute);
  if (hours > 0) {
    return `${String(hours)}時間${String(minutes)}分`;
  }
  return `${String(minutes)}分${String(seconds % secondsPerMinute)}秒`;
}

// 作成中なら段階と始まってからの時間（now は今の時刻。UTC のミリ秒）
function runningDetail(request: RequestResponse, now: number): string[] {
  if (request.state !== "running" || request.startedAt === null) {
    return [];
  }
  return [stageLabels[request.stage ?? ""] ?? "台本", formatElapsed(now - request.startedAt)];
}

// PC が返した依頼（待ちの並びの順）を、作成中と取り消し中 → 待ち → 失敗 の順の行にする。同じまとまりの中は PC の並びのまま。
// 表に無い状態（完了）は出さない
export function queueRows(requests: readonly RequestResponse[], now: number): QueueRow[] {
  const sorted = stateGroups.flatMap((group) => requests.filter((request) => group.includes(request.state)));
  let waiting = 0;
  return sorted.map((request) => {
    // stateGroups の状態だけを並べたので、表に必ずある
    const view = stateViews[request.state] ?? { label: request.state, badge: "default" };
    const kind = kindLabels[request.kind] ?? "";
    let { label } = view;
    if (request.state === "waiting") {
      waiting += 1;
      label = `待ち ${String(waiting)}番目`;
    }
    return {
      id: request.id,
      state: request.state,
      title: request.title === "" ? kind : request.title,
      detail: [kind, ...runningDetail(request, now)].filter((part) => part !== "").join(" · "),
      status: { label, kind: view.badge },
      errorSummary: request.errorSummary ?? "",
      cancelable: cancelableStates.has(request.state),
      retryable: request.state === "failed",
    };
  });
}

// 失敗した依頼があるか（下のタブの「キュー」の印。ui.md の「失敗した依頼があれば印を付ける」）
export function hasFailedRequest(requests: readonly RequestResponse[]): boolean {
  return requests.some((request) => request.state === "failed");
}

// 今頼むと入る作成キューの番目（待ちの数 + 1。デザインの「送ると作成キューのN番目に入ります」）
export function nextQueuePlace(requests: readonly RequestResponse[]): number {
  return requests.filter((request) => request.state === "waiting").length + 1;
}

// 依頼が待ちなら、待ちの中の何番目か（デザインの「作成キューのN番目に入りました」）。待ちでないか一覧に無ければ undefined
export function queuePlace(requests: readonly RequestResponse[], requestId: string): number | undefined {
  const index = requests.filter((request) => request.state === "waiting").findIndex((r) => r.id === requestId);
  return index === -1 ? undefined : index + 1;
}
