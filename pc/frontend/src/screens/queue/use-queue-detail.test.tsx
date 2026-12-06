import type { ReactNode } from "react";
import { createElement } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type {
  AgentConnectionResponse,
  QueueWorkerResponse,
  RequestResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { QueueRow } from "./use-queue";
import { queueRows } from "./use-queue";
import type { LogLine } from "./use-queue-detail";
import { formatElapsed, useQueueDetail, waitingNotice } from "./use-queue-detail";

// bindings の手書きの差し替え。テストごとに答えを決める
const fakes = vi.hoisted(() => ({
  progress: null as unknown,
  connections: [] as unknown[],
  logs: [] as unknown[],
  logCalls: [] as string[],
}));

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", () => ({
  QueueWorkerService: { Get: () => Promise.resolve(fakes.progress) },
  AgentConnectionService: { List: () => Promise.resolve({ items: fakes.connections }) },
  RequestLogService: {
    List: ({ requestId }: { requestId: string }) => {
      fakes.logCalls.push(requestId);
      return Promise.resolve({ items: fakes.logs });
    },
  },
}));

const sixtyFiveSeconds = 65_000;
const oneHour = 3_600_000;
const logAt = Date.parse("2026-01-01T00:00:00Z");

function labels(facts: ReadonlyArray<{ label: string }>): string[] {
  return facts.map((f) => f.label);
}

// ログの行の、文と失敗かどうか
function summarize(lines: readonly LogLine[]): Array<[string, boolean]> {
  return lines.map((l) => [l.message, l.error]);
}

const idle: QueueWorkerResponse = { requestId: "", stage: "", startedAt: 0, lastLine: "", limits: [] };
const connected = (agent: string): AgentConnectionResponse => ({ agent, state: "connected", reason: "" });

beforeEach(() => {
  fakes.progress = idle;
  fakes.connections = [connected("claude_code"), connected("codex")];
  fakes.logs = [];
  fakes.logCalls = [];
});

function rowOf(o: Partial<RequestResponse>): QueueRow {
  const request: RequestResponse = {
    id: "r1",
    kind: "root_create",
    state: "waiting",
    title: "行列",
    queuePosition: 1,
    revision: 0,
    origin: "pc",
    agent: "claude_code",
    instruction: "行列を3分で",
    errorSummary: null,
    createdAt: Date.parse("2026-01-01T00:00:00Z"),
    ...o,
  };
  const [row] = queueRows([request]);
  if (row === undefined) {
    throw new Error("行が無い");
  }
  return row;
}

function renderDetail(row: QueueRow) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(QueryClientProvider, { client: queryClient }, children);
  return renderHook((r: QueueRow) => useQueueDetail(r), { wrapper, initialProps: row });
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
    limits: Array<{ agent: string; resetAt: number }>;
    connection: string | undefined;
    want: { title: string; description: RegExp } | undefined;
  }> = [
    {
      name: "上限に当たっていれば、その旨と今日の戻る時刻を示す",
      agent: "claude_code",
      limits: [{ agent: "claude_code", resetAt: Date.parse("2026-01-01T11:00") }],
      connection: "connected",
      want: { title: "Claude Codeの利用の上限に達しています", description: /^11:00ごろに戻ります/u },
    },
    {
      name: "戻る時刻がほかの日なら日付も示す",
      agent: "codex",
      limits: [{ agent: "codex", resetAt: Date.parse("2026-01-02T01:00") }],
      connection: "connected",
      want: { title: "Codexの利用の上限に達しています", description: /^1月2日\(金\) 1:00ごろに戻ります/u },
    },
    {
      name: "つながっていなければその旨を示す",
      agent: "claude_code",
      limits: [],
      connection: "disconnected",
      want: { title: "Claude Codeとつながっていません", description: /つながると/u },
    },
    {
      name: "つないでいる間もつながっていないとして示す",
      agent: "codex",
      limits: [{ agent: "claude_code", resetAt: now }],
      connection: "connecting",
      want: { title: "Codexとつながっていません", description: /つながると/u },
    },
    {
      name: "つながっていて上限でもなければ示さない",
      agent: "claude_code",
      limits: [],
      connection: "connected",
      want: undefined,
    },
    {
      name: "接続の様子をまだ読んでいなければ示さない",
      agent: "claude_code",
      limits: [],
      connection: undefined,
      want: undefined,
    },
    { name: "作成の AI の無い依頼には示さない", agent: null, limits: [], connection: "disconnected", want: undefined },
  ];
  it.each(cases)("$name", ({ agent, limits, connection, want }) => {
    const got = waitingNotice(agent, limits, connection, now);
    if (want === undefined) {
      expect(got).toBeUndefined();
      return;
    }
    expect(got?.title).toBe(want.title);
    expect(got?.description).toMatch(want.description);
  });
});

describe("useQueueDetail", () => {
  it("作成中のこの依頼なら、段階・経過時間・最後の1行を示し、項目に段階と経過時間を足す", async () => {
    fakes.progress = {
      requestId: "r1",
      stage: "voice",
      startedAt: Date.now() - sixtyFiveSeconds,
      lastLine: "声を作っています",
      limits: [],
    } satisfies QueueWorkerResponse;
    const { result } = renderDetail(rowOf({ state: "running" }));
    await waitFor(() => {
      expect(result.current.running?.stage).toBe("声");
    });
    expect(result.current.running?.lastLine).toBe("声を作っています");
    expect(result.current.running?.elapsed).toMatch(/^1分\d+秒$/u);
    expect(labels(result.current.facts)).toEqual(["依頼元", "作成のAI", "依頼した時刻", "段階", "経過時間"]);
    expect(result.current.waiting).toBeUndefined();
  });

  it("処理役が作っているのが別の依頼なら、作成中の様子を示さない", async () => {
    fakes.progress = { ...idle, requestId: "r9", stage: "script", startedAt: Date.now() };
    const { result } = renderDetail(rowOf({ state: "running" }));
    await waitFor(() => {
      expect(fakes.logCalls).toEqual([]);
    });
    expect(result.current.running).toBeUndefined();
    expect(labels(result.current.facts)).toEqual(["依頼元", "作成のAI", "依頼した時刻"]);
  });

  it("待ちの依頼の AI が上限なら、上限の知らせを示す", async () => {
    fakes.progress = { ...idle, limits: [{ agent: "claude_code", resetAt: Date.now() + oneHour }] };
    const { result } = renderDetail(rowOf({ state: "waiting" }));
    await waitFor(() => {
      expect(result.current.waiting?.title).toBe("Claude Codeの利用の上限に達しています");
    });
  });

  it("失敗した依頼には、待ちの知らせも作成中の様子も示さない", async () => {
    fakes.connections = [{ agent: "claude_code", state: "disconnected", reason: "exited" }];
    const { result } = renderDetail(rowOf({ state: "failed", errorSummary: "接続が切れた" }));
    await waitFor(() => {
      expect(labels(result.current.facts)).toEqual(["依頼元", "作成のAI", "依頼した時刻"]);
    });
    expect(result.current.waiting).toBeUndefined();
    expect(result.current.running).toBeUndefined();
  });

  it("ログは開くまで読まず、開くと読み、ほかの依頼を選ぶと閉じる", async () => {
    fakes.logs = [
      { seq: 1, at: logAt, level: "info", message: "台本を書きます" },
      { seq: 2, at: logAt, level: "error", message: "接続が切れた" },
    ];
    const { result, rerender } = renderDetail(rowOf({ id: "r1", state: "failed" }));
    expect(result.current.log.open).toBe(false);
    expect(fakes.logCalls).toEqual([]);

    act(() => {
      result.current.log.toggle();
    });
    await waitFor(() => {
      expect(summarize(result.current.log.lines)).toEqual([
        ["台本を書きます", false],
        ["接続が切れた", true],
      ]);
    });
    expect(fakes.logCalls).toEqual(["r1"]);

    rerender(rowOf({ id: "r2", state: "done" }));
    expect(result.current.log.open).toBe(false);
  });
});
