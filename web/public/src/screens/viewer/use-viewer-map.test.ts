import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerWith, fakeFetch, mapBody, queryWrapper, releaseHeld, resetFakes, sentRequests } from "./viewer-fakes";
import type { ViewerMapView } from "./use-viewer-map";
import { useViewerMap } from "./use-viewer-map";

vi.stubGlobal("fetch", fakeFetch);
beforeEach(resetFakes);
afterEach(cleanup);

const required = { status: 401, body: { code: "PASSPHRASE_REQUIRED" } };
const wrong = { status: 403, body: { code: "WRONG_PASSPHRASE" } };
const limited = { status: 429, body: { code: "RATE_LIMITED" } };
const ok = { status: 200, body: mapBody };

// 最初に合言葉なしで送る1回
const firstRequests = 1;

function renderViewer() {
  const { wrapper } = queryWrapper();
  return renderHook(() => useViewerMap("secretproj01"), { wrapper });
}

describe("useViewerMap", () => {
  const cases: Array<{
    name: string;
    answers: Array<{ status: number; body: unknown }>;
    submits: string[];
    wantBodies: unknown[];
    wantView: ViewerMapView;
  }> = [
    {
      name: "誰でも見られるマップは、合言葉なしで取ってそのまま見せる",
      answers: [ok],
      submits: [],
      wantBodies: [{}],
      wantView: { kind: "map", map: mapBody.map },
    },
    {
      name: "合言葉が要るなら、文の無い合言葉の入力を出す",
      answers: [required],
      submits: [],
      wantBodies: [{}],
      wantView: { kind: "passphrase", message: "", pending: false },
    },
    {
      name: "間違えたら「合言葉が違います」を出す",
      answers: [required, wrong],
      submits: ["wrongwrong22"],
      wantBodies: [{}, { passphrase: "wrongwrong22" }],
      wantView: { kind: "passphrase", message: "合言葉が違います", pending: false },
    },
    {
      name: "同じ合言葉を送り直したら、もう一度送る",
      answers: [required, wrong, wrong],
      submits: ["wrongwrong22", "wrongwrong22"],
      wantBodies: [{}, { passphrase: "wrongwrong22" }, { passphrase: "wrongwrong22" }],
      wantView: { kind: "passphrase", message: "合言葉が違います", pending: false },
    },
    {
      name: "止められたら、15分おいてからの文を出す",
      answers: [required, limited],
      submits: ["wrongwrong22"],
      wantBodies: [{}, { passphrase: "wrongwrong22" }],
      wantView: {
        kind: "passphrase",
        message: "合言葉を5回間違えたため、しばらく見られません。15分ほどおいてから、もう一度お試しください。",
        pending: false,
      },
    },
    {
      name: "正しい合言葉ならマップを見せる",
      answers: [required, ok],
      submits: ["abcdefgh2345"],
      wantBodies: [{}, { passphrase: "abcdefgh2345" }],
      wantView: { kind: "map", map: mapBody.map },
    },
    {
      name: "公開していなければ、公開していない文を出す",
      answers: [{ status: 404, body: { code: "NOT_FOUND" } }],
      submits: [],
      wantBodies: [{}],
      wantView: {
        kind: "error",
        text: {
          title: "このプロジェクトは公開されていません。",
          description: "公開をやめたか、住所が違います。公開中のプロジェクトから選び直してください。",
        },
      },
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerWith(...tt.answers);
      const { result } = renderViewer();
      await waitFor(() => {
        expect(sentRequests).toHaveLength(1);
        expect(result.current.view.kind).not.toBe("loading");
      });
      for (const [index, passphrase] of tt.submits.entries()) {
        act(() => {
          result.current.submit(passphrase);
        });
        // oxlint-disable-next-line no-await-in-loop -- 送るたびに答えを待ってから次を送る（送る順を確かめるため）
        await waitFor(() => {
          expect(sentRequests).toHaveLength(firstRequests + index + 1);
          expect(result.current.view).not.toMatchObject({ pending: true });
        });
      }
      expect(sentRequests.map((request) => request.body)).toStrictEqual(tt.wantBodies);
      // 取り次ぎ役は application/json でない要求を INVALID_INPUT で断る
      expect(sentRequests.map((request) => request.contentType)).toStrictEqual(
        tt.wantBodies.map(() => "application/json"),
      );
      expect(result.current.view).toStrictEqual(tt.wantView);
    });
  }
});

describe("useViewerMap の送っている間", () => {
  const pendingCases: Array<{
    name: string;
    before: Array<{ status: number; body: unknown }>;
    passphrase: string;
    after: { status: number; body: unknown };
  }> = [
    {
      name: "新しい合言葉を送っている間も、読み込み中に替えず合言葉の入力を出す",
      before: [required],
      passphrase: "abcdefgh2345",
      after: ok,
    },
    {
      name: "同じ合言葉を送り直している間も、合言葉の入力を出し、誤りの文を空に戻す",
      before: [required, wrong],
      passphrase: "wrongwrong22",
      after: wrong,
    },
  ];

  for (const tt of pendingCases) {
    it(tt.name, async () => {
      answerWith(...tt.before, "hold", tt.after);
      const { result } = renderViewer();
      await waitFor(() => {
        expect(result.current.view.kind).toBe("passphrase");
      });
      if (tt.before.length > 1) {
        act(() => {
          result.current.submit(tt.passphrase);
        });
        await waitFor(() => {
          expect(result.current.view).toMatchObject({ message: "合言葉が違います", pending: false });
        });
      }
      act(() => {
        result.current.submit(tt.passphrase);
      });
      await waitFor(() => {
        expect(sentRequests).toHaveLength(tt.before.length + 1);
        expect(result.current.view).toStrictEqual({ kind: "passphrase", message: "", pending: true });
      });
      act(releaseHeld);
      await waitFor(() => {
        expect(result.current.view).not.toMatchObject({ pending: true });
      });
    });
  }
});

describe("useViewerMap のやり直し", () => {
  it("合言葉を送った後の失敗から「もう一度試す」を押した間は、合言葉の入力ではなく読み込み中を出す", async () => {
    answerWith(required, { status: 400, body: { code: "FAILED" } }, "hold", ok);
    const { result } = renderViewer();
    await waitFor(() => {
      expect(result.current.view.kind).toBe("passphrase");
    });
    act(() => {
      result.current.submit("abcdefgh2345");
    });
    await waitFor(() => {
      expect(result.current.view.kind).toBe("error");
    });
    act(() => {
      result.current.retry();
    });
    await waitFor(() => {
      // 合言葉なし・合言葉・やり直しの3回
      expect(sentRequests).toHaveLength(firstRequests + 1 + 1);
      expect(result.current.view).toStrictEqual({ kind: "loading" });
    });
    act(releaseHeld);
    await waitFor(() => {
      expect(result.current.view).toStrictEqual({ kind: "map", map: mapBody.map });
    });
    expect(sentRequests.map((request) => request.body)).toStrictEqual([
      {},
      { passphrase: "abcdefgh2345" },
      { passphrase: "abcdefgh2345" },
    ]);
  });
});
