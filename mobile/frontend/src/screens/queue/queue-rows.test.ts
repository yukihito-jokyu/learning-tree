import { describe, expect, it } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { formatElapsed, hasFailedRequest, nextQueuePlace, queuePlace, queueRows } from "./queue-rows";

const startedAt = Date.parse("2026-12-10T01:00:00Z");
// 始めてから2分10秒たった時刻
const later = startedAt + Date.parse("1970-01-01T00:02:10Z");

function request(fields: Partial<RequestResponse> & Pick<RequestResponse, "id" | "state">): RequestResponse {
  return {
    kind: "root_create",
    title: "",
    queuePosition: 0,
    stage: null,
    startedAt: null,
    errorSummary: null,
    ...fields,
  };
}

// PC が返す並び（待ちの並びの順）。完了と取り消し中も混ざる
const requests: RequestResponse[] = [
  request({ id: "d1", state: "done", title: "第1回", queuePosition: 1 }),
  request({ id: "f1", state: "failed", title: "ACPのセッション", kind: "derive_create", queuePosition: 2 }),
  request({ id: "w1", state: "waiting", title: "io.Copy", kind: "derive_create", queuePosition: 3 }),
  request({ id: "r1", state: "running", title: "第4回", queuePosition: 4, stage: "voice", startedAt }),
  request({ id: "x1", state: "waiting", title: "", kind: "export", queuePosition: 5 }),
  request({ id: "c1", state: "canceling", title: "第5回", queuePosition: 6, startedAt }),
];

describe("queueRows", () => {
  it("作成中と取り消し中、待ち（並びの順）、失敗の順に並べ、完了は出さない", () => {
    const rows = queueRows(requests, later);
    expect(rows.map((row) => row.id)).toEqual(["r1", "c1", "w1", "x1", "f1"]);
  });

  it("札は状態の名前で、待ちは何番目かを添える。題の無い依頼は種類の名前にする", () => {
    const rows = queueRows(requests, later);
    expect(rows.map((row) => [row.title, row.status.label, row.status.kind])).toEqual([
      ["第4回", "作成中", "warning"],
      ["第5回", "取り消し中", "default"],
      ["io.Copy", "待ち 1番目", "default"],
      ["書き出し", "待ち 2番目", "default"],
      ["ACPのセッション", "失敗", "destructive"],
    ]);
  });

  it("補足は種類の名前で、作成中は段階と始まってからの時間を添える", () => {
    const rows = queueRows(requests, later);
    expect(rows.map((row) => row.detail)).toEqual(["元の動画 · 声 · 2分10秒", "元の動画", "派生", "書き出し", "派生"]);
  });

  it("取り消せるのは待ち・作成中・失敗、もう一度試せるのは失敗だけ", () => {
    const rows = queueRows(requests, startedAt);
    expect(rows.map((row) => [row.id, row.cancelable, row.retryable])).toEqual([
      ["r1", true, false],
      ["c1", false, false],
      ["w1", true, false],
      ["x1", true, false],
      ["f1", true, true],
    ]);
  });
});

describe("formatElapsed", () => {
  it.each([
    { ms: 0, want: "0分0秒" },
    { ms: -5000, want: "0分0秒" },
    { ms: 59_999, want: "0分59秒" },
    { ms: 3_725_000, want: "1時間2分" },
  ])("$ms ミリ秒は $want", ({ ms, want }) => {
    expect(formatElapsed(ms)).toBe(want);
  });
});

describe("作成キューの何番目か", () => {
  it("失敗した依頼があるか", () => {
    expect(hasFailedRequest(requests)).toBe(true);
    expect(hasFailedRequest(requests.filter((r) => r.state !== "failed"))).toBe(false);
  });

  it("次に頼むと入る番目は、待ちの数 + 1", () => {
    const first = 1;
    const third = 3;
    expect(nextQueuePlace(requests)).toBe(third);
    expect(nextQueuePlace([])).toBe(first);
  });

  it("依頼が待ちなら、待ちの中の何番目か。待ちでないか一覧に無ければ undefined", () => {
    const second = 2;
    expect(queuePlace(requests, "x1")).toBe(second);
    expect(queuePlace(requests, "r1")).toBeUndefined();
    expect(queuePlace(requests, "none")).toBeUndefined();
  });
});
