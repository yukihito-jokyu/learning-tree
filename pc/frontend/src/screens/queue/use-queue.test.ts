import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { QueueFilter } from "./use-queue";
import { useQueue } from "./use-queue";

afterEach(cleanup);

function request(fields: Partial<RequestResponse> & Pick<RequestResponse, "id" | "state">): RequestResponse {
  return {
    kind: "root_create",
    title: fields.id,
    queuePosition: 0,
    revision: 0,
    origin: "pc",
    agent: "claude_code",
    model: null,
    instruction: null,
    errorSummary: null,
    createdAt: 0,
    stage: null,
    startedAt: null,
    lastLine: null,
    resetAt: null,
    ...fields,
  };
}

// 中核は待ちの並びの順で返す。わざと並べ方とは違う順に置く
const requests = [
  request({ id: "done-old", state: "done", queuePosition: 1, createdAt: 10 }),
  request({ id: "failed-old", state: "failed", queuePosition: 2, createdAt: 20 }),
  request({ id: "waiting-b", state: "waiting", queuePosition: 6, createdAt: 30 }),
  request({ id: "running", state: "running", queuePosition: 4, createdAt: 40 }),
  request({ id: "waiting-a", state: "waiting", queuePosition: 5, createdAt: 50 }),
  request({ id: "failed-new", state: "failed", queuePosition: 7, createdAt: 60 }),
  request({ id: "canceling", state: "canceling", queuePosition: 3, createdAt: 70 }),
  request({ id: "done-new", state: "done", queuePosition: 8, createdAt: 80 }),
];

describe("useQueue の並べ方と順番", () => {
  it("作成中と取り消し中 → 待ち（並びの順）→ 失敗 → 完了 の順にし、失敗と完了は新しく頼んだものを上にする", () => {
    const { result } = renderHook(() => useQueue(requests));

    expect(result.current.rows.map((row) => [row.request.id, row.order, row.status.label])).toEqual([
      ["canceling", "取り消し中", "取り消し中"],
      ["running", "作成中", "作成中"],
      ["waiting-a", "1", "待ち 1番目"],
      ["waiting-b", "2", "待ち 2番目"],
      ["failed-new", "—", "失敗"],
      ["failed-old", "—", "失敗"],
      ["done-new", "—", "完了"],
      ["done-old", "—", "完了"],
    ]);
  });

  it("表に無い状態は「すべて」のいちばん下に「不明」で出す", () => {
    const { result } = renderHook(() =>
      useQueue([request({ id: "x", state: "canceled" }), request({ id: "d", state: "done" })]),
    );

    expect(result.current.rows.map((row) => [row.request.id, row.status.label])).toEqual([
      ["d", "完了"],
      ["x", "不明"],
    ]);
  });

  it("題が無い依頼は種類の名前を題にし、補足に種類と作成の AI を並べ、頼んだ所を呼び名にする", () => {
    const { result } = renderHook(() =>
      useQueue([request({ id: "r", state: "waiting", title: "", agent: "codex", origin: "phone" })]),
    );

    expect(result.current.rows[0]).toMatchObject({
      title: "元の動画",
      detail: "元の動画 · Codex",
      origin: "スマホから",
      agent: "Codex",
    });
  });

  it("書き出しは、補足に種類の名前だけを出す（作成の AI を使わない）", () => {
    const { result } = renderHook(() =>
      useQueue([request({ id: "e", state: "waiting", kind: "export", title: "第1回 fmt", agent: null })]),
    );

    expect(result.current.rows[0]).toMatchObject({ title: "第1回 fmt", detail: "書き出し", agent: "" });
  });

  it("YouTube に上げる依頼は、補足に種類の名前だけを出す（作成の AI を使わない）", () => {
    const { result } = renderHook(() =>
      useQueue([request({ id: "y", state: "waiting", kind: "youtube_upload", title: "第1回 fmt", agent: null })]),
    );

    expect(result.current.rows[0]).toMatchObject({ title: "第1回 fmt", detail: "YouTubeに上げる", agent: "" });
  });

  it("30日後の掃除が入れた YouTube の設定を変える依頼は、動画が無いので題にも補足にも種類の名前を出す", () => {
    const { result } = renderHook(() =>
      useQueue([request({ id: "u", state: "waiting", kind: "youtube_update", title: "", agent: null })]),
    );

    expect(result.current.rows[0]).toMatchObject({
      title: "YouTubeの設定を変える",
      detail: "YouTubeの設定を変える",
      agent: "",
    });
  });

  it("指示での手直しは、補足に「手直し」と作成の AI を出す", () => {
    const { result } = renderHook(() =>
      useQueue([request({ id: "f", state: "waiting", kind: "instruct_fix", title: "第1回 fmt", agent: "codex" })]),
    );

    expect(result.current.rows[0]).toMatchObject({ title: "第1回 fmt", detail: "手直し · Codex", agent: "Codex" });
  });
});

describe("useQueue の絞り込み", () => {
  const cases: Array<{ name: string; filter: QueueFilter; want: string[] }> = [
    {
      name: "すべて",
      filter: "all",
      want: ["canceling", "running", "waiting-a", "waiting-b", "failed-new", "failed-old", "done-new", "done-old"],
    },
    { name: "作成中と待ち", filter: "active", want: ["canceling", "running", "waiting-a", "waiting-b"] },
    { name: "失敗", filter: "failed", want: ["failed-new", "failed-old"] },
    { name: "完了", filter: "done", want: ["done-new", "done-old"] },
  ];

  for (const tt of cases) {
    it(`${tt.name}で絞ると、その状態の行だけを並べ方のまま出し、件数はその行の数になる`, () => {
      const { result } = renderHook(() => useQueue(requests));

      act(() => {
        result.current.changeFilter(tt.filter);
      });

      expect(result.current.filter).toBe(tt.filter);
      expect(result.current.rows.map((row) => row.request.id)).toEqual(tt.want);
    });
  }

  it("待ちの順番は、絞り込んでも全体の並びで数える", () => {
    const { result } = renderHook(() => useQueue(requests));

    act(() => {
      result.current.changeFilter("active");
    });

    expect(result.current.rows.find((row) => row.request.id === "waiting-b")?.order).toBe("2");
  });
});

describe("useQueue の選んでいる依頼", () => {
  it("まだ選んでいなければ、見えている最初の依頼にする", () => {
    const { result } = renderHook(() => useQueue(requests));

    expect(result.current.selected?.request.id).toBe("canceling");
  });

  it("選んだ依頼が絞り込みで見えなくなったら見えている最初の依頼にし、見えるように戻したら選んだ依頼に戻す", () => {
    const { result } = renderHook(() => useQueue(requests));
    act(() => {
      result.current.select("done-old");
    });
    expect(result.current.selected?.request.id).toBe("done-old");

    act(() => {
      result.current.changeFilter("failed");
    });
    expect(result.current.selected?.request.id).toBe("failed-new");

    act(() => {
      result.current.changeFilter("all");
    });
    expect(result.current.selected?.request.id).toBe("done-old");
  });

  it("絞り込んで1件も無ければ、選んでいる依頼は無い", () => {
    const { result } = renderHook(() => useQueue([request({ id: "w", state: "waiting" })]));

    act(() => {
      result.current.changeFilter("done");
    });

    expect(result.current.rows).toEqual([]);
    expect(result.current.selected).toBeUndefined();
  });
});
