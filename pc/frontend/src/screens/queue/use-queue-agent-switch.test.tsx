import { cleanup } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type {
  AgentConnectionResponse,
  RequestResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  answerConnections,
  answerList,
  answerSwitchAgent,
  holdSwitchAgent,
  appError,
  queuedRequest,
  resetFakes,
  shownToasts,
  switchAgentCalls,
} from "./queue-fakes";
import { focusName, renderSwitch } from "./queue-agent-switch-harness";
import { agentOptions } from "./use-queue-agent-switch";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  RequestService: (await import("./queue-fakes")).fakeRequestService,
  AgentConnectionService: (await import("./queue-fakes")).fakeAgentConnectionService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./queue-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const waiting = queuedRequest({ id: "w", queuePosition: 2, revision: 3, agent: "claude_code" });
const running = queuedRequest({ id: "r", state: "running", queuePosition: 1, agent: "claude_code" });
const noAgent = queuedRequest({ id: "n", queuePosition: 3, agent: null, instruction: null });

describe("useQueueAgentSwitch の開くとき", () => {
  // 待ちで、作成の AI を持つ依頼だけ開く
  const cases: Array<{ name: string; selectedId: string; wantSwitchable: boolean }> = [
    { name: "待ちの依頼は、今の AI を選んだまま開く", selectedId: "w", wantSwitchable: true },
    { name: "作成中の依頼は変えられず、開かない", selectedId: "r", wantSwitchable: false },
    { name: "作成の AI を持たない依頼は変えられず、開かない", selectedId: "n", wantSwitchable: false },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerList([running, waiting, noAgent]);
      const { hook, step } = await renderSwitch(tt.selectedId);

      await step((sw) => {
        sw.open();
      });

      expect(hook().switchable).toBe(tt.wantSwitchable);
      expect(hook().dialogOpen).toBe(tt.wantSwitchable);
      expect(hook().unchanged).toBe(true);
    });
  }
});

const connected = (agent: string): AgentConnectionResponse => ({ agent, state: "connected", reason: "", models: [] });

describe("agentOptions", () => {
  const cases: Array<{
    name: string;
    connections: AgentConnectionResponse[] | undefined;
    want: Array<[string | undefined, boolean]>;
  }> = [
    {
      name: "どちらもつながっていれば、状態を添え、つながっていない印を付けない",
      connections: [connected("claude_code"), connected("codex")],
      want: [
        ["つながっている", false],
        ["つながっている", false],
      ],
    },
    {
      name: "つながっていない AI と、つないでいる途中の AI に印を付ける（選べなくはしない）",
      connections: [
        { agent: "claude_code", state: "connecting", reason: "", models: [] },
        { agent: "codex", state: "disconnected", reason: "login_required", models: [] },
      ],
      want: [
        ["つないでいる", true],
        ["つながっていない", true],
      ],
    },
    {
      name: "つながりを読めていないときは、状態も印も付けない",
      connections: undefined,
      want: [
        [undefined, false],
        [undefined, false],
      ],
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const got = agentOptions(tt.connections);
      expect(got.map((option) => option.value)).toEqual(["claude_code", "codex"]);
      expect(got.map((option) => [option.description, option.disconnected])).toEqual(tt.want);
    });
  }
});

describe("useQueueAgentSwitch の選ぶとき", () => {
  const cases: Array<{ name: string; choose: string; wantDisconnected: boolean; wantUnchanged: boolean }> = [
    {
      name: "つながっていない AI も選べ、選ぶと注記の印が立つ",
      choose: "codex",
      wantDisconnected: true,
      wantUnchanged: false,
    },
    {
      name: "今と同じ AI に戻すと、保存するを押せない",
      choose: "claude_code",
      wantDisconnected: false,
      wantUnchanged: true,
    },
    { name: "知らない値は選ばず、前の選択のまま", choose: "gemini", wantDisconnected: true, wantUnchanged: false },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerConnections([
        { agent: "claude_code", state: "connected", reason: "", models: [] },
        { agent: "codex", state: "disconnected", reason: "login_required", models: [] },
      ]);
      answerList([running, waiting]);
      const { hook, step } = await renderSwitch("w");

      await step((sw) => {
        sw.open();
      });
      await step((sw) => {
        sw.choose("codex");
      });
      await step((sw) => {
        sw.choose(tt.choose);
      });

      expect(hook().choiceDisconnected).toBe(tt.wantDisconnected);
      expect(hook().unchanged).toBe(tt.wantUnchanged);
    });
  }
});

type SaveCase = {
  name: string;
  answer: unknown;
  // 送った後の読み直しで中核が返す一覧。null なら変わらない
  listAfter: RequestResponse[] | null;
  wantToasts: string[];
  wantOpen: boolean;
  wantChoice: string;
  wantUnchanged: boolean;
  wantError: string | null;
  // 見るときだけ書く Banner の説明
  wantErrorDescription?: string;
  wantClosedError: string | null;
  // null なら見ない（閉じたときに開いたボタンへ戻すのは dialog の close に任せている）
  wantFocus: string | null;
};

// Codex を選んで送って失敗し、モーダルが開いたまま選んだものが残る場面の既定
const failedSave: Omit<SaveCase, "name" | "answer" | "wantError"> = {
  listAfter: null,
  wantToasts: [],
  wantOpen: true,
  wantChoice: "codex",
  wantUnchanged: false,
  wantClosedError: null,
  wantFocus: "保存する",
};

const saveCases: SaveCase[] = [
  {
    ...failedSave,
    name: "成功したら、開いたときの版と選んだ AI を送り、Toast を出して閉じる",
    answer: { revision: 4, queuePosition: 2 },
    listAfter: [running, { ...waiting, revision: 4, agent: "codex" }],
    wantToasts: ["作成のAIを Codex に変えました"],
    wantOpen: false,
    wantUnchanged: true,
    wantError: null,
    wantFocus: null,
  },
  {
    ...failedSave,
    name: "処理役が先に取り出した STATE_CONFLICT は閉じ、「状態が変わりました」を残してその文へ移る",
    answer: appError("STATE_CONFLICT", "running"),
    listAfter: [
      { ...running, state: "done" },
      { ...waiting, state: "running", revision: 4 },
    ],
    wantOpen: false,
    wantChoice: "claude_code",
    wantUnchanged: true,
    wantError: null,
    wantClosedError: "状態が変わりました。",
    wantFocus: "誤り",
  },
  {
    ...failedSave,
    name: "別の画面で同じ AI に変えられた REVISION_CONFLICT は、今の AI だけを示し、保存するが押せないので選んでいる選択肢へ移る",
    answer: appError("REVISION_CONFLICT"),
    listAfter: [running, { ...waiting, revision: 4, agent: "codex" }],
    wantUnchanged: true,
    wantError: "別の画面でAIが変わりました。",
    wantErrorDescription: "今のAIは Codex です。",
    wantFocus: "Codex",
  },
  {
    ...failedSave,
    name: "並べ替えで版だけが進んだ REVISION_CONFLICT は、共通の文を出し、フォーカスを保存するへ戻す",
    answer: appError("REVISION_CONFLICT"),
    listAfter: [running, { ...waiting, revision: 4, queuePosition: 5 }],
    wantError: "別の画面で変わりました。",
  },
  {
    ...failedSave,
    name: "中核の REQUEST_INVALID_AGENT は Banner に出し、選んでいる選択肢へ移る",
    answer: appError("REQUEST_INVALID_AGENT"),
    wantError: "作成のAIが正しくありません。",
    wantFocus: "Codex",
  },
  {
    ...failedSave,
    name: "保存できなかった（SAVE_FAILED）ときは Banner に出し、フォーカスを保存するへ戻す",
    answer: appError("SAVE_FAILED"),
    wantError: "保存できませんでした。",
  },
];

describe("useQueueAgentSwitch の保存するとき", () => {
  for (const tt of saveCases) {
    it(tt.name, async () => {
      answerList([running, waiting], tt.listAfter);
      const { hook, holdAndSave } = await renderSwitch("w");

      expect(await holdAndSave("codex", tt.answer)).toBe(true);

      expect(switchAgentCalls).toEqual([{ requestId: "w", expectedRevision: 3, agent: "codex" }]);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(hook().dialogOpen).toBe(tt.wantOpen);
      expect(hook().choice).toBe(tt.wantChoice);
      expect(hook().unchanged).toBe(tt.wantUnchanged);
      expect(hook().error?.title ?? null).toBe(tt.wantError);
      if (tt.wantErrorDescription !== undefined) {
        expect(hook().error?.description).toBe(tt.wantErrorDescription);
      }
      expect(hook().closedError?.title ?? null).toBe(tt.wantClosedError);
      if (tt.wantFocus !== null) {
        expect(focusName()).toBe(tt.wantFocus);
      }
    });
  }
});

describe("useQueueAgentSwitch の今と同じ AI のとき", () => {
  it("保存するを押せず、押せない理由の文に結び、押しても中核を呼ばない", async () => {
    answerList([running, waiting]);
    const { hook, step, resend } = await renderSwitch("w");

    await step((sw) => {
      sw.open();
    });
    await resend();

    const button = document.querySelector<HTMLButtonElement>("button");
    expect(hook().unchanged).toBe(true);
    expect(button?.disabled).toBe(true);
    expect(button?.getAttribute("aria-describedby")).toBe(hook().unchangedNoteId);
    expect(switchAgentCalls).toEqual([]);
  });
});

describe("useQueueAgentSwitch の送り直し", () => {
  it("版だけが進んだ REVISION_CONFLICT の後に送り直すと、読み直した版と選んだ AI で送る", async () => {
    answerList([running, waiting], [running, { ...waiting, revision: 4, queuePosition: 5 }]);
    answerSwitchAgent(appError("REVISION_CONFLICT"));
    const { hook, save, resend } = await renderSwitch("w");

    await save("codex");
    answerSwitchAgent({ revision: 5, queuePosition: 5 });
    await resend();

    expect(switchAgentCalls).toEqual([
      { requestId: "w", expectedRevision: 3, agent: "codex" },
      { requestId: "w", expectedRevision: 4, agent: "codex" },
    ]);
    expect(hook().dialogOpen).toBe(false);
    expect(shownToasts).toEqual(["作成のAIを Codex に変えました"]);
  });

  it("答えが返るまでは、続けて押しても1回しか送らず、閉じない", async () => {
    answerList([running, waiting]);
    const release = holdSwitchAgent({ revision: 4, queuePosition: 2 });
    const { hook, step, save, resend } = await renderSwitch("w");

    await save("codex");
    expect(hook().saving).toBe(true);
    await resend();
    await step((sw) => {
      sw.close();
    });
    expect(hook().dialogOpen).toBe(true);

    await step(release);

    expect(switchAgentCalls).toEqual([{ requestId: "w", expectedRevision: 3, agent: "codex" }]);
    expect(hook().dialogOpen).toBe(false);
  });
});
