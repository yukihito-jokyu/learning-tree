import { useState, useSyncExternalStore } from "react";
import { useQuery } from "@tanstack/react-query";
import { formatDate, formatTime } from "@learning-tree/ui/lib/format";
import type {
  AgentConnectionResponse,
  AgentLimitResponse,
  QueueWorkerResponse,
  RequestLogResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { agentLabel, toConnectionState } from "../../agent-connection";
import { getClock, subscribeClock, subscribeNothing } from "../../clock";
import { agentConnectionListQueryOptions } from "../../queries/agent-connection";
import { queueWorkerQueryOptions, requestLogQueryOptions } from "../../queries/request";
import type { QueueRow } from "./use-queue";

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

export function runningView(progress: QueueWorkerResponse, now: number): RunningView {
  return {
    stage: stageLabels[progress.stage] ?? "台本",
    elapsed: formatElapsed(now - progress.startedAt),
    lastLine: progress.lastLine,
  };
}

// 待ちの依頼が、依頼の AI の上限か、つながっていないことで進まないときの知らせ。上限を先に見る（上限の間もつながっているため）
export function waitingNotice(
  agent: string | null,
  limits: readonly AgentLimitResponse[],
  connectionState: string | undefined,
  now: number,
): WaitingNotice | undefined {
  if (agent === null) {
    return undefined;
  }
  const name = agentLabel(agent);
  const limit = limits.find((l) => l.agent === agent);
  if (limit !== undefined) {
    return {
      title: `${name}の利用の上限に達しています`,
      description: `${formatResetAt(limit.resetAt, now)}ごろに戻ります。戻ると、順番どおりに作り始めます。`,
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

// 右の枠の項目の並び。作成中は段階と経過時間を足す。値の無い項目は出さない
export function detailFacts(row: QueueRow, running: RunningView | undefined): Fact[] {
  const { createdAt } = row.request;
  return [
    { label: "依頼元", value: row.origin },
    { label: "作成のAI", value: row.agent },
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

// 作成中のこの依頼の進み具合。処理役が作っているのが別の依頼なら無し
function currentProgress(
  request: QueueRow["request"],
  progress: QueueWorkerResponse | undefined,
): QueueWorkerResponse | undefined {
  return request.state === "running" && progress?.requestId === request.id ? progress : undefined;
}

// 待ちの依頼の知らせ。待ちでなければ無し
function waitingOf(
  request: QueueRow["request"],
  progress: QueueWorkerResponse | undefined,
  connections: readonly AgentConnectionResponse[] | undefined,
  now: number,
): WaitingNotice | undefined {
  if (request.state !== "waiting") {
    return undefined;
  }
  const connectionState = connections?.find((c) => c.agent === request.agent)?.state;
  return waitingNotice(request.agent, progress?.limits ?? [], connectionState, now);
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
  const { data: progress } = useQuery(queueWorkerQueryOptions());
  const { data: connections } = useQuery(agentConnectionListQueryOptions());
  const log = useRequestLog(request.id);

  const current = currentProgress(request, progress);
  // 作成中の依頼を見ているあいだだけ、1秒ごとに経過時間を数え直す
  const now = useSyncExternalStore(current === undefined ? subscribeNothing : subscribeClock, getClock);
  const running = current === undefined ? undefined : runningView(current, now);

  return {
    facts: detailFacts(row, running),
    running,
    waiting: waitingOf(request, progress, connections, now),
    log,
  };
}
