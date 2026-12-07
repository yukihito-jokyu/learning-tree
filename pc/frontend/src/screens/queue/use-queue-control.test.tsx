import { act, cleanup, render, renderHook, waitFor } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { appError, queryWrapper } from "./queue-fakes";
import { QueueControlButton } from "./queue-control";
import { isPaused, useQueueControl } from "./use-queue-control";

// 中核の運転の状態の記録をまねる。Pause と Resume は設計書の遷移のとおりに変え、変えた後の状態を返す
const fake = vi.hoisted(() => {
  const state = {
    runState: "active",
    running: false,
    getError: null as Error | null,
    callError: null as Error | null,
    calls: [] as string[],
    toasts: [] as string[],
    // 設定すると、Pause と Resume はこの約束が解けるまで答えない
    hold: null as Promise<void> | null,
  };
  const answer = async (name: string, next: () => string) => {
    state.calls.push(name);
    if (state.hold !== null) {
      await state.hold;
    }
    if (state.callError !== null) {
      throw state.callError;
    }
    state.runState = next();
    return { runState: state.runState };
  };
  return {
    state,
    service: {
      Get: () =>
        state.getError === null ? Promise.resolve({ runState: state.runState }) : Promise.reject(state.getError),
      Pause: () =>
        answer("pause", () => {
          if (state.runState !== "active") {
            return state.runState;
          }
          return state.running ? "stopping" : "stopped";
        }),
      Resume: () => answer("resume", () => "active"),
    },
  };
});

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", () => ({
  QueueControlService: fake.service,
}));
vi.mock("@learning-tree/ui/components/toast", () => ({
  showToast: ({ message }: { message: string }) => {
    fake.state.toasts.push(message);
  },
}));

beforeEach(() => {
  Object.assign(fake.state, {
    runState: "active",
    running: false,
    getError: null,
    callError: null,
    calls: [],
    toasts: [],
    hold: null,
  });
});

afterEach(cleanup);

async function renderControl() {
  const { wrapper } = queryWrapper();
  const view = renderHook(() => useQueueControl(), { wrapper });
  await waitFor(() => {
    expect(view.result.current.ready).toBe(true);
  });
  return view;
}

describe("isPaused", () => {
  const cases: Array<{ runState: string | undefined; want: boolean }> = [
    { runState: "active", want: false },
    { runState: "stopping", want: true },
    { runState: "stopped", want: true },
    { runState: undefined, want: false },
  ];
  for (const tt of cases) {
    it(`${String(tt.runState)} は ${String(tt.want)}`, () => {
      expect(isPaused(tt.runState)).toBe(tt.want);
    });
  }
});

describe("運転の状態ごとの出し方と、押したときの答え", () => {
  const stoppingBanner = "キューを止めています";
  const stoppedBanner = "キューを止めました";
  const cases: Array<{
    name: string;
    runState: string;
    running: boolean;
    wantPaused: boolean;
    wantBanner: string | null;
    wantCall: string;
    wantToast: string;
    wantAfterPaused: boolean;
    wantAfterBanner: string | null;
  }> = [
    {
      name: "動いていて作成中があれば、止める予約にし、作成中の1本の後に止まると知らせる",
      runState: "active",
      running: true,
      wantPaused: false,
      wantBanner: null,
      wantCall: "pause",
      wantToast: "キューを止めました。作成中の1本が終わったら止まります",
      wantAfterPaused: true,
      wantAfterBanner: stoppingBanner,
    },
    {
      name: "動いていて作成中が無ければ、すぐ止める",
      runState: "active",
      running: false,
      wantPaused: false,
      wantBanner: null,
      wantCall: "pause",
      wantToast: "キューを止めました",
      wantAfterPaused: true,
      wantAfterBanner: stoppedBanner,
    },
    {
      name: "止める予約なら、再開する",
      runState: "stopping",
      running: true,
      wantPaused: true,
      wantBanner: stoppingBanner,
      wantCall: "resume",
      wantToast: "キューを再開しました",
      wantAfterPaused: false,
      wantAfterBanner: null,
    },
    {
      name: "止まっていれば、再開する",
      runState: "stopped",
      running: false,
      wantPaused: true,
      wantBanner: stoppedBanner,
      wantCall: "resume",
      wantToast: "キューを再開しました",
      wantAfterPaused: false,
      wantAfterBanner: null,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      fake.state.runState = tt.runState;
      fake.state.running = tt.running;
      const { result } = await renderControl();

      expect(result.current.paused).toBe(tt.wantPaused);
      expect(result.current.banner?.title ?? null).toBe(tt.wantBanner);

      await act(async () => {
        result.current.toggle();
        await Promise.resolve();
      });

      await waitFor(() => {
        expect(result.current.paused).toBe(tt.wantAfterPaused);
      });
      expect(fake.state.calls).toEqual([tt.wantCall]);
      expect(fake.state.toasts).toEqual([tt.wantToast]);
      expect(result.current.banner?.title ?? null).toBe(tt.wantAfterBanner);
      expect(result.current.error).toBeNull();
      expect(result.current.pending).toBe(false);
    });
  }
});

it("運転の状態を読めないときは、ボタンも帯も出さない", async () => {
  fake.state.getError = appError("INTERNAL");
  const { wrapper, queryClient } = queryWrapper();
  const { result } = renderHook(() => useQueueControl(), { wrapper });

  await waitFor(() => {
    expect(queryClient.getQueryState(["queue-control", "detail"])?.status).toBe("error");
  });
  expect(result.current.ready).toBe(false);
  expect(result.current.banner).toBeNull();

  // 読めないまま押しても送らない
  act(() => {
    result.current.toggle();
  });
  expect(fake.state.calls).toEqual([]);
});

it("止められなかったら誤りを出して知らせず、次に押したときに消す", async () => {
  const { result } = await renderControl();
  fake.state.callError = appError("SAVE_FAILED");

  await act(async () => {
    result.current.toggle();
    await Promise.resolve();
  });

  await waitFor(() => {
    expect(result.current.error?.title).toBe("保存できませんでした。");
  });
  expect(fake.state.toasts).toEqual([]);
  expect(result.current.paused).toBe(false);

  fake.state.callError = null;
  await act(async () => {
    result.current.toggle();
    await Promise.resolve();
  });

  await waitFor(() => {
    expect(result.current.paused).toBe(true);
  });
  expect(result.current.error).toBeNull();
});

it("答えが来るまでは押せなくし、続けて押しても1回だけ送る", async () => {
  const held: { resolve?: () => void } = {};
  fake.state.hold = new Promise<void>((resolve) => {
    held.resolve = resolve;
  });
  const { result } = await renderControl();

  act(() => {
    result.current.toggle();
  });
  await waitFor(() => {
    expect(result.current.pending).toBe(true);
  });
  act(() => {
    result.current.toggle();
  });
  expect(fake.state.calls).toEqual(["pause"]);

  await act(async () => {
    held.resolve?.();
    await Promise.resolve();
  });
  await waitFor(() => {
    expect(result.current.pending).toBe(false);
  });
  expect(fake.state.calls).toEqual(["pause"]);
  expect(result.current.paused).toBe(true);
});

// 画面と同じくフックの答えでボタンを描く台
function ControlButton() {
  return createElement(QueueControlButton, { control: useQueueControl() });
}

describe("押した後のフォーカス", () => {
  const cases: Array<{ name: string; runState: string; callError: Error | null; want: string }> = [
    {
      name: "止めたら、出ている「キューを再開する」へ戻す",
      runState: "active",
      callError: null,
      want: "キューを再開する",
    },
    {
      name: "再開したら、出ている「キューを止める」へ戻す",
      runState: "stopped",
      callError: null,
      want: "キューを止める",
    },
    {
      name: "止められなかったときも、押したボタンへ戻す",
      runState: "active",
      callError: appError("SAVE_FAILED"),
      want: "キューを止める",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      fake.state.runState = tt.runState;
      fake.state.callError = tt.callError;
      const held: { resolve?: () => void } = {};
      fake.state.hold = new Promise<void>((resolve) => {
        held.resolve = resolve;
      });
      const { wrapper } = queryWrapper();
      render(createElement(ControlButton), { wrapper });
      const button = await waitFor(() => {
        const found = document.querySelector("button");
        if (found === null) {
          throw new Error("ボタンが無い");
        }
        return found;
      });

      // キーボードで押したときと同じく、フォーカスのあるボタンを押す
      button.focus();
      act(() => {
        button.click();
      });
      await waitFor(() => {
        expect(button.disabled).toBe(true);
      });
      // ブラウザは押せなくなったボタンからフォーカスを外す（jsdom は外さないので、同じにする）
      button.blur();
      expect(document.activeElement).toBe(document.body);

      await act(async () => {
        held.resolve?.();
        await Promise.resolve();
      });

      await waitFor(() => {
        expect(document.activeElement?.textContent).toBe(tt.want);
      });
      const focused = document.activeElement;
      expect(focused instanceof HTMLButtonElement && !focused.disabled).toBe(true);
    });
  }
});
