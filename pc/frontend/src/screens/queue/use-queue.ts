import { useState } from "react";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agents } from "../../agents";

// 作成キューの画面の判断。絞り込み・並べ方・順番と状態の示し方・選んでいる依頼を決める。部品はこの答えを見せるだけ

// 絞り込み（ui.md の「すべて・作成中と待ち・失敗・完了」）
export type QueueFilter = "all" | "active" | "failed" | "done";

export const queueFilters: ReadonlyArray<{ value: QueueFilter; label: string }> = [
  { value: "all", label: "すべて" },
  { value: "active", label: "作成中と待ち" },
  { value: "failed", label: "失敗" },
  { value: "done", label: "完了" },
];

// 状態ごとの、並べる組・示す名前・Badge の種類・絞り込み（common.md の「作成の依頼の状態」）。
// 組の小さいものから上に並べる。作成中と取り消し中を先に、待ちを順番どおりに、その後に失敗と完了を置く
type StateView = {
  group: number;
  label: string;
  badge: "default" | "success" | "warning" | "destructive";
  // この状態を出す絞り込み。all は「すべて」にだけ出す
  filter: QueueFilter;
};

const stateViews: Record<string, StateView> = {
  running: { group: 0, label: "作成中", badge: "warning", filter: "active" },
  canceling: { group: 0, label: "取り消し中", badge: "warning", filter: "active" },
  waiting: { group: 1, label: "待ち", badge: "default", filter: "active" },
  failed: { group: 2, label: "失敗", badge: "destructive", filter: "failed" },
  done: { group: 3, label: "完了", badge: "success", filter: "done" },
};

// 表に無い状態（取り消し済みは中核が返さない）は、絞り込みの「すべて」にだけ出し、いちばん下に置く
const unknownView: StateView = { group: 4, label: "不明", badge: "default", filter: "all" };

const kindLabels: Record<string, string> = {
  root_create: "元の動画",
  derive_create: "派生",
  export: "書き出し",
  youtube_upload: "YouTubeに上げる",
  youtube_update: "YouTubeの設定を変える",
  apply_fix: "声の作り直し",
  instruct_fix: "手直し",
};

const originLabels: Record<string, string> = {
  pc: "このPC",
  phone: "スマホから",
};

export type QueueRow = {
  request: RequestResponse;
  // 表の題。動画が無い依頼は種類の名前にする
  title: string;
  // 題の下の補足（依頼の種類と作成の AI）
  detail: string;
  // 「順番」の列。待ちは上から何番目か、作成中と取り消し中は状態の名前、ほかは「—」
  order: string;
  status: { label: string; badge: StateView["badge"] };
  origin: string;
  agent: string;
};

function viewOf(state: string): StateView {
  return stateViews[state] ?? unknownView;
}

function agentLabel(agent: string | null): string {
  return agents.find((a) => a.value === agent)?.label ?? "";
}

// 中核が返した依頼（待ちの並びの順）を、画面の並べ方の行にする。
// 作成中と取り消し中 → 待ち（待ちの並びの順）→ 失敗 → 完了 の順にし、失敗と完了は新しく頼んだものを上にする
export function queueRows(requests: readonly RequestResponse[]): QueueRow[] {
  const sorted = requests.toSorted((a, b) => {
    const group = viewOf(a.state).group - viewOf(b.state).group;
    if (group !== 0) {
      return group;
    }
    return viewOf(a.state).group <= viewOf("waiting").group
      ? a.queuePosition - b.queuePosition
      : b.createdAt - a.createdAt;
  });
  let waiting = 0;
  return sorted.map((request) => {
    const view = viewOf(request.state);
    const kind = kindLabels[request.kind] ?? "";
    const agent = agentLabel(request.agent);
    let order = "—";
    let label = view.label;
    if (request.state === "waiting") {
      waiting += 1;
      order = String(waiting);
      label = `待ち ${String(waiting)}番目`;
    } else if (view.group === 0) {
      order = view.label;
    }
    return {
      request,
      title: request.title === "" ? kind : request.title,
      detail: [kind, agent].filter((part) => part !== "").join(" · "),
      order,
      status: { label, badge: view.badge },
      origin: originLabels[request.origin] ?? request.origin,
      agent,
    };
  });
}

export function filterRows(rows: readonly QueueRow[], filter: QueueFilter): QueueRow[] {
  return filter === "all" ? [...rows] : rows.filter((row) => viewOf(row.request.state).filter === filter);
}

// 選んだ依頼が絞り込みで見えなくなったか、まだ選んでいないときは、見えている最初の依頼にする
export function pickRow(rows: readonly QueueRow[], selectedId: string | undefined): QueueRow | undefined {
  return rows.find((row) => row.request.id === selectedId) ?? rows[0];
}

// 絞り込みと選んだ依頼を持つ。onChoose は、行を選んだときと絞り込みを変えたときに呼ぶ（右の枠の依頼が替わるので、
// 取り消しが断られた知らせを消す。use-queue-cancel.ts の useQueueCancelNotice の clear を渡す）
export function useQueue(requests: readonly RequestResponse[], onChoose?: () => void) {
  const [filter, setFilter] = useState<QueueFilter>("all");
  const [selectedId, setSelectedId] = useState<string>();
  const rows = filterRows(queueRows(requests), filter);
  return {
    filter,
    changeFilter: (next: QueueFilter) => {
      onChoose?.();
      setFilter(next);
    },
    rows,
    selected: pickRow(rows, selectedId),
    select: (id: string) => {
      onChoose?.();
      setSelectedId(id);
    },
  };
}
