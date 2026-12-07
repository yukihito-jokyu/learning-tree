import { useState, useSyncExternalStore } from "react";
import { useQuery } from "@tanstack/react-query";
import { formatDate, formatTime } from "@learning-tree/ui/lib/format";
import type {
  AgentConnectionResponse,
  RequestLogResponse,
  RequestResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentLabel, modelLabel, toConnectionState } from "../../agent-connection";
import { getClock, subscribeClock, subscribeNothing } from "../../clock";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";
import { requestLogQueryOptions } from "../../queries/request";
import type { QueueRow } from "./use-queue";
import { detailTitleId } from "./use-queue-cancel";

// 選んだ依頼の中身の判断。作成中の段階・経過時間・AI の最後の1行、待ちの依頼の AI がつながっていないときと上限のときの知らせ、
// ログの開け閉めと行を決める。部品はこの答えを見せるだけ

// 段階の名前（ui.md の「作成キュー」の表示状態の「台本・声・書き出し」）
const stageLabels: Record<string, string> = {
  script: "台本",
  voice: "声",
  export: "書き出し",
};

export type RunningView = {
  stage: string;
  elapsed: string;
  // 作成の AI の最後の1行。まだ何も言っていなければ空
  lastLine: string;
};

export type WaitingNotice = {
  title: string;
  description: string;
};

export type LogLine = {
  seq: number;
  at: string;
  message: string;
  // 失敗の行は色と太さに加え、読み上げでも分かるよう「失敗」と添える
  error: boolean;
};

const msPerSecond = 1000;
const secondsPerMinute = 60;
const secondsPerHour = 3600;

// 始まってからの時間。1時間を超えたら時間と分、それまでは分と秒で示す
export function formatElapsed(ms: number): string {
  const seconds = Math.max(0, Math.floor(ms / msPerSecond));
  const hours = Math.floor(seconds / secondsPerHour);
  const minutes = Math.floor((seconds % secondsPerHour) / secondsPerMinute);
  if (hours > 0) {
    return `${String(hours)}時間${String(minutes)}分`;
  }
  return `${String(minutes)}分${String(seconds % secondsPerMinute)}秒`;
}

// 戻る時刻。今日なら時刻だけ、ほかの日なら日付も添える
function formatResetAt(resetAt: number, now: number): string {
  const time = formatTime(resetAt);
  return formatDate(resetAt) === formatDate(now) ? time : `${formatDate(resetAt)} ${time}`;
}

// 作成中の依頼の段階・経過時間・最後の1行。作成中でない（始めた時刻が無い）ときは無し
export function runningView(request: RequestResponse, now: number): RunningView | undefined {
  if (request.state !== "running" || request.startedAt === null) {
    return undefined;
  }
  return {
    stage: stageLabels[request.stage ?? ""] ?? "台本",
    elapsed: formatElapsed(now - request.startedAt),
    lastLine: request.lastLine ?? "",
  };
}

// 待ちの依頼が、依頼の AI の上限か、つながっていないことで進まないときの知らせ。上限を先に見る（上限の間もつながっているため）。
// 戻る時刻を過ぎた上限は、一覧を読み直す前でも上限とせず、その時点の理由（つながっていないなど）を示す
export function waitingNotice(
  agent: string | null,
  resetAt: number | null,
  connectionState: string | undefined,
  now: number,
): WaitingNotice | undefined {
  if (agent === null) {
    return undefined;
  }
  const name = agentLabel(agent);
  if (resetAt !== null && resetAt > now) {
    return {
      title: `${name}の利用の上限に達しています`,
      description: `${formatResetAt(resetAt, now)}ごろに戻ります。戻ると、順番どおりに作り始めます。`,
    };
  }
  if (connectionState !== undefined && toConnectionState(connectionState) !== "connected") {
    return {
      title: `${name}とつながっていません`,
      description: "つながると、順番どおりに作り始めます。左のメニューの下で、接続の様子を確かめられます。",
    };
  }
  return undefined;
}

export type Fact = { label: string; value: string };

// 右の枠の項目の並び。作成中は段階と経過時間を足す。作成の AI が要る依頼には、作成の AI の後にモデルを足す
// （今の一覧の表示名、無ければ値、NULL なら「AIの既定」。ui.md の作成キュー）。値の無い項目は出さない
export function detailFacts(
  row: QueueRow,
  running: RunningView | undefined,
  connections: readonly AgentConnectionResponse[] = [],
): Fact[] {
  const { createdAt, agent, model } = row.request;
  return [
    { label: "依頼元", value: row.origin },
    { label: "作成のAI", value: row.agent },
    { label: "モデル", value: agent === null ? "" : modelLabel(connections, agent, model) },
    { label: "依頼した時刻", value: `${formatDate(createdAt)} ${formatTime(createdAt)}` },
    { label: "段階", value: running?.stage ?? "" },
    { label: "経過時間", value: running?.elapsed ?? "" },
  ].filter((fact) => fact.value !== "");
}

export function logLines(logs: readonly RequestLogResponse[]): LogLine[] {
  return logs.map((log) => ({
    seq: log.seq,
    at: formatTime(log.at),
    message: log.message,
    error: log.level === "error",
  }));
}

// 待ちの依頼の知らせ。待ちでなければ無し
function waitingOf(
  request: RequestResponse,
  connections: readonly AgentConnectionResponse[] | undefined,
  now: number,
): WaitingNotice | undefined {
  if (request.state !== "waiting") {
    return undefined;
  }
  const connectionState = connections?.find((c) => c.agent === request.agent)?.state;
  return waitingNotice(request.agent, request.resetAt, connectionState, now);
}

// 依頼のログの開け閉めと行。ほかの依頼を選ぶと閉じる
function useRequestLog(requestId: string) {
  const [openId, setOpenId] = useState<string>();
  const open = openId === requestId;
  const logs = useQuery({ ...requestLogQueryOptions(requestId), enabled: open });
  return {
    open,
    toggle: () => {
      setOpenId(open ? undefined : requestId);
    },
    lines: logLines(logs.data ?? []),
    pending: open && logs.isPending,
    failed: logs.error !== null,
    retry: () => {
      void logs.refetch();
    },
  };
}

export function useQueueDetail(row: QueueRow) {
  const { request } = row;
  const { data: connections } = useQuery(agentConnectionListQueryOptions());
  const log = useRequestLog(request.id);

  // 作成中の依頼と、上限の戻る時刻のある待ちの依頼を見ているあいだだけ、1秒ごとに数え直す
  const ticking =
    (request.state === "running" && request.startedAt !== null) ||
    (request.state === "waiting" && request.resetAt !== null);
  const now = useSyncExternalStore(ticking ? subscribeClock : subscribeNothing, getClock);
  const running = runningView(request, now);

  return {
    facts: detailFacts(row, running, connections),
    running,
    waiting: waitingOf(request, connections, now),
    log,
    // 依頼の題の id。取り消し中にした後に、フォーカスをここへ移す（use-queue-cancel.ts）
    titleId: detailTitleId,
  };
}
