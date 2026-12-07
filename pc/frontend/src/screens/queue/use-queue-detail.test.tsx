import { act, renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type {
  AgentConnectionResponse,
  RequestResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerConnections, answerLogs, logCalls, queryWrapper, queuedRequest, resetFakes } from "./queue-fakes";
import type { QueueRow } from "./use-queue";
import { queueRows } from "./use-queue";
import type { LogLine } from "./use-queue-detail";
import { formatElapsed, useQueueDetail, waitingNotice } from "./use-queue-detail";
import { untilReset } from "../../queries/request";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => {
  const fakes = await import("./queue-fakes");
  return {
    AgentConnectionService: fakes.fakeAgentConnectionService,
    RequestLogService: fakes.fakeRequestLogService,
  };
});

const sixtyFiveSeconds = 65_000;
const oneHour = 3_600_000;
const msPerSecond = 1000;
const logAt = Date.parse("2026-01-01T00:00:00Z");
const baseFacts = ["依頼元", "作成のAI", "モデル", "依頼した時刻"];

// ログの行の、文と失敗かどうか
function summarize(lines: readonly LogLine[]): Array<[string, boolean]> {
  return lines.map((l) => [l.message, l.error]);
}

const connected = (agent: string): AgentConnectionResponse => ({ agent, state: "connected", reason: "", models: [] });

beforeEach(() => {
  resetFakes();
  answerConnections([connected("claude_code"), connected("codex")]);
});

function rowOf(o: Partial<RequestResponse>): QueueRow {
  const [row] = queueRows([
    queuedRequest({ id: "r1", title: "行列", instruction: "行列を3分で", createdAt: logAt, ...o }),
  ]);
  if (row === undefined) {
    throw new Error("行が無い");
  }
  return row;
}

function renderDetail(row: QueueRow) {
  const { wrapper } = queryWrapper();
  return renderHook((r: QueueRow) => useQueueDetail(r), { wrapper, initialProps: row });
}

// フックの答えのうち、表で比べる部分
function viewOf(detail: ReturnType<typeof useQueueDetail>) {
  return {
    stage: detail.running?.stage,
    lastLine: detail.running?.lastLine,
    facts: detail.facts.map((f) => f.label),
    waiting: detail.waiting?.title,
  };
}

describe("formatElapsed", () => {
  const cases: Array<{ name: string; ms: number; want: string }> = [
    { name: "1時間未満は分と秒", ms: 192_000, want: "3分12秒" },
    { name: "1時間を超えたら時間と分", ms: 3_780_000, want: "1時間3分" },
    { name: "時計が始めた時刻より前なら0", ms: -5000, want: "0分0秒" },
  ];
  it.each(cases)("$name", ({ ms, want }) => {
    expect(formatElapsed(ms)).toBe(want);
  });
});

describe("waitingNotice", () => {
  const now = Date.parse("2026-01-01T09:00");
  const cases: Array<{
    name: string;
    agent: string | null;
    resetAt: number | null;
    connection: string | undefined;
    want: { title: string; description: RegExp } | undefined;
  }> = [
    {
      name: "上限に当たっていれば、その旨と今日の戻る時刻を示す",
      agent: "claude_code",
      resetAt: Date.parse("2026-01-01T11:00"),
      connection: "connected",
      want: { title: "Claude Codeの利用の上限に達しています", description: /^11:00ごろに戻ります/u },
    },
    {
      name: "戻る時刻がほかの日なら日付も示す",
      agent: "codex",
      resetAt: Date.parse("2026-01-02T01:00"),
      connection: "connected",
      want: { title: "Codexの利用の上限に達しています", description: /^1月2日\(金\) 1:00ごろに戻ります/u },
    },
    {
      name: "戻る時刻を過ぎた上限は示さず、その時点の理由（つながっていない）を示す",
      agent: "claude_code",
      resetAt: Date.parse("2026-01-01T08:59"),
      connection: "disconnected",
      want: { title: "Claude Codeとつながっていません", description: /つながると/u },
    },
    {
      name: "戻る時刻ちょうどの上限は示さない",
      agent: "claude_code",
      resetAt: now,
      connection: "connected",
      want: undefined,
    },
    {
      name: "つながっていなければその旨を示す",
      agent: "claude_code",
      resetAt: null,
      connection: "disconnected",
      want: { title: "Claude Codeとつながっていません", description: /つながると/u },
    },
    {
      name: "つないでいる間もつながっていないとして示す",
      agent: "codex",
      resetAt: null,
      connection: "connecting",
      want: { title: "Codexとつながっていません", description: /つながると/u },
    },
    {
      name: "つながっていて上限でもなければ示さない",
      agent: "claude_code",
      resetAt: null,
      connection: "connected",
      want: undefined,
    },
    {
      name: "接続の様子をまだ読んでいなければ示さない",
      agent: "claude_code",
      resetAt: null,
      connection: undefined,
      want: undefined,
    },
    {
      name: "作成の AI の無い依頼には示さない",
      agent: null,
      resetAt: null,
      connection: "disconnected",
      want: undefined,
    },
  ];
  it.each(cases)("$name", ({ agent, resetAt, connection, want }) => {
    const got = waitingNotice(agent, resetAt, connection, now);
    if (want === undefined) {
      expect(got).toBeUndefined();
      return;
    }
    expect(got?.title).toBe(want.title);
    expect(got?.description).toMatch(want.description);
  });
});

// 戻る時刻が 2026-01-01 の time の待ちの依頼
function resetAtOf(time: string): RequestResponse {
  return queuedRequest({ id: time, resetAt: Date.parse(`2026-01-01T${time}`) });
}

describe("untilReset", () => {
  const now = Date.parse("2026-01-01T09:00");
  const cases: Array<{ name: string; items: RequestResponse[] | undefined; want: number | false }> = [
    { name: "まだ読んでいなければ読み直さない", items: undefined, want: false },
    { name: "戻る時刻のある依頼が無ければ読み直さない", items: [queuedRequest({ id: "a" })], want: false },
    {
      name: "いちばん早い戻る時刻の1秒後に読み直す",
      items: [resetAtOf("11:00"), resetAtOf("10:00")],
      want: oneHour + msPerSecond,
    },
    { name: "過ぎた戻る時刻は数えない", items: [resetAtOf("08:00")], want: false },
  ];
  it.each(cases)("$name", ({ items, want }) => {
    expect(untilReset(items, now)).toBe(want);
  });
});

describe("useQueueDetail", () => {
  const cases: Array<{
    name: string;
    request: Partial<RequestResponse>;
    connections?: AgentConnectionResponse[];
    want: ReturnType<typeof viewOf>;
    // 経過時間の形。作成中でなければ空
    elapsed: RegExp;
  }> = [
    {
      name: "作成中なら、段階と最後の1行を示し、項目に段階と経過時間を足す",
      request: {
        state: "running",
        stage: "voice",
        startedAt: Date.now() - sixtyFiveSeconds,
        lastLine: "声を作っています",
      },
      want: {
        stage: "声",
        lastLine: "声を作っています",
        facts: [...baseFacts, "段階", "経過時間"],
        waiting: undefined,
      },
      elapsed: /^1分\d+秒$/u,
    },
    {
      name: "作成中で段階と最後の1行がまだ無ければ、台本と空の行にする",
      request: { state: "running", startedAt: Date.now() },
      want: { stage: "台本", lastLine: "", facts: [...baseFacts, "段階", "経過時間"], waiting: undefined },
      elapsed: /^0分\d+秒$/u,
    },
    {
      name: "待ちの依頼の AI が上限なら、上限の知らせを示す",
      request: { state: "waiting", resetAt: Date.now() + oneHour },
      want: {
        stage: undefined,
        lastLine: undefined,
        facts: baseFacts,
        waiting: "Claude Codeの利用の上限に達しています",
      },
      elapsed: /^$/u,
    },
    {
      name: "待ちの依頼の AI とつながっていなければ、その旨を示す",
      request: { state: "waiting" },
      connections: [{ agent: "claude_code", state: "disconnected", reason: "exited", models: [] }],
      want: { stage: undefined, lastLine: undefined, facts: baseFacts, waiting: "Claude Codeとつながっていません" },
      elapsed: /^$/u,
    },
    {
      name: "上限の戻る時刻を過ぎても待ちのままなら、上限ではなくつながっていないことを示す",
      request: { state: "waiting", resetAt: Date.now() - oneHour },
      connections: [{ agent: "claude_code", state: "disconnected", reason: "exited", models: [] }],
      want: { stage: undefined, lastLine: undefined, facts: baseFacts, waiting: "Claude Codeとつながっていません" },
      elapsed: /^$/u,
    },
    {
      name: "失敗した依頼には、待ちの知らせも作成中の様子も示さない",
      request: { state: "failed", errorSummary: "接続が切れた" },
      connections: [{ agent: "claude_code", state: "disconnected", reason: "exited", models: [] }],
      want: { stage: undefined, lastLine: undefined, facts: baseFacts, waiting: undefined },
      elapsed: /^$/u,
    },
  ];
  it.each(cases)("$name", async ({ request, connections, want, elapsed }) => {
    if (connections !== undefined) {
      answerConnections(connections);
    }
    const { result } = renderDetail(rowOf(request));
    await waitFor(() => {
      expect(viewOf(result.current)).toEqual(want);
    });
    expect(result.current.running?.elapsed ?? "").toMatch(elapsed);
  });

  it("ログは開くまで読まず、開くと読み、ほかの依頼を選ぶと閉じる", async () => {
    answerLogs([
      { seq: 1, at: logAt, level: "info", message: "台本を書きます" },
      { seq: 2, at: logAt, level: "error", message: "接続が切れた" },
    ]);
    const { result, rerender } = renderDetail(rowOf({ id: "r1", state: "failed" }));
    expect(result.current.log.open).toBe(false);
    expect(logCalls).toEqual([]);

    act(() => {
      result.current.log.toggle();
    });
    await waitFor(() => {
      expect(summarize(result.current.log.lines)).toEqual([
        ["台本を書きます", false],
        ["接続が切れた", true],
      ]);
    });
    expect(logCalls).toEqual(["r1"]);

    rerender(rowOf({ id: "r2", state: "done" }));
    expect(result.current.log.open).toBe(false);
  });
});
