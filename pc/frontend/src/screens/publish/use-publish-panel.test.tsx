import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { PublicationResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  answerPublish,
  appError,
  publication,
  publishedRequests,
  queryWrapper,
  resetFakes,
  shownToasts,
} from "./publish-fakes";
import { rootsRuleText, usePublishPanel } from "./use-publish-panel";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  PublicationService: (await import("./publish-fakes")).fakePublicationService,
  VideoService: (await import("./publish-fakes")).fakeVideoService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./publish-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

type Panel = ReturnType<typeof usePublishPanel>;

function renderPanel(target: PublicationResponse) {
  return renderHook(() => usePublishPanel({ publication: target }), queryWrapper());
}

async function run(action: () => Promise<void> | void) {
  await act(async () => {
    await action();
  });
}

// 送った中身・出した知らせ・確かめの開き閉じ・欄の下と Banner の文・示した合言葉を確かめる
const cases: Array<{
  name: string;
  target: PublicationResponse;
  answer?: unknown;
  act: (panel: () => Panel) => Promise<void>;
  wantRequests: unknown[];
  wantToasts: string[];
  wantConfirming: boolean;
  wantRootsError?: string;
  wantBanner?: { title: string; toSettings: boolean };
  wantPassphrase?: string | null;
}> = [
  {
    name: "公開していなければ、公開するで確かめを開くだけで送らない",
    target: publication(),
    act: async (panel) => {
      await run(() => panel().start());
    },
    wantRequests: [],
    wantToasts: [],
    wantConfirming: true,
  },
  {
    name: "確かめで公開すると、選んだ範囲と見られる人を送り、作った合言葉を示す",
    target: publication(),
    answer: { runId: "r1", requestCount: 2, passphrase: "abcdefghjkmn" },
    act: async (panel) => {
      await run(() => {
        panel().changeViewer("passphrase");
      });
      await run(() => panel().start());
      await run(() => panel().confirm());
    },
    wantRequests: [{ projectId: "p1", scope: "all", rootVideoIDs: [], viewer: "passphrase", renewPassphrase: false }],
    wantToasts: ["「Go」の公開を始めました"],
    wantConfirming: false,
    wantPassphrase: "abcdefghjkmn",
  },
  {
    name: "選んだ元の動画が無ければ、送らずに一覧の下に文を出す",
    target: publication(),
    act: async (panel) => {
      await run(() => {
        panel().changeScope("selected");
      });
      await run(() => panel().start());
    },
    wantRequests: [],
    wantToasts: [],
    wantConfirming: false,
    wantRootsError: rootsRuleText,
  },
  {
    name: "公開中なら、反映するで確かめずに送る",
    target: publication({ state: "published", scope: "selected", rootVideoIDs: ["v1"] }),
    act: async (panel) => {
      await run(() => panel().start());
    },
    wantRequests: [
      { projectId: "p1", scope: "selected", rootVideoIDs: ["v1"], viewer: "link", renewPassphrase: false },
    ],
    wantToasts: ["「Go」の反映を始めました"],
    wantConfirming: false,
    wantPassphrase: null,
  },
  {
    name: "合言葉を作り直すと、作り直す印を付けて送る",
    target: publication({ state: "published", viewer: "passphrase", hasPassphrase: true }),
    answer: { runId: "r2", requestCount: 0, passphrase: "nmkjhgfedcba" },
    act: async (panel) => {
      await run(() => panel().renewPassphrase());
    },
    wantRequests: [{ projectId: "p1", scope: "all", rootVideoIDs: [], viewer: "passphrase", renewPassphrase: true }],
    wantToasts: ["「Go」の反映を始めました"],
    wantConfirming: false,
    wantPassphrase: "nmkjhgfedcba",
  },
  {
    name: "YouTube がつながっていなければ、確かめを閉じて設定への移り方を Banner で示す",
    target: publication(),
    answer: appError("YOUTUBE_NOT_CONNECTED"),
    act: async (panel) => {
      await run(() => panel().start());
      await run(() => panel().confirm());
    },
    wantRequests: [{ projectId: "p1", scope: "all", rootVideoIDs: [], viewer: "link", renewPassphrase: false }],
    wantToasts: [],
    wantConfirming: false,
    wantBanner: { title: "YouTube のアカウントがつながっていません。", toSettings: true },
  },
];

describe("usePublishPanel", () => {
  for (const tt of cases) {
    it(tt.name, async () => {
      if (tt.answer !== undefined) {
        answerPublish(tt.answer);
      }
      const { result } = renderPanel(tt.target);
      await tt.act(() => result.current);

      expect(publishedRequests).toEqual(tt.wantRequests);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(result.current.confirming).toBe(tt.wantConfirming);
      expect(result.current.rootsError).toBe(tt.wantRootsError);
      const { banner } = result.current;
      expect(banner === null ? undefined : { title: banner.title, toSettings: banner.toSettings }).toEqual(
        tt.wantBanner,
      );
      if (tt.wantPassphrase !== undefined) {
        expect(result.current.passphrase).toBe(tt.wantPassphrase);
      }
    });
  }

  it("リンクをコピーすると、公開リンクを写して知らせる", async () => {
    const written: string[] = [];
    vi.stubGlobal("navigator", {
      clipboard: {
        writeText: (text: string) => {
          written.push(text);
          return Promise.resolve();
        },
      },
    });
    const { result } = renderPanel(publication({ state: "published", pageUrl: "https://study.example.com/p/abc" }));
    await run(() => result.current.copyLink());
    vi.unstubAllGlobals();

    expect(written).toEqual(["https://study.example.com/p/abc"]);
    expect(shownToasts).toEqual(["リンクをコピーしました"]);
  });
});
