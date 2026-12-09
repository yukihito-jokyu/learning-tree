import { act, cleanup, render, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { addPairedDevice } from "../../paired-devices";
import { appError, queryWrapper } from "./settings-fakes";
import { formatPairingCode, minutesLeft, usePairingCode } from "./use-pairing-code";

// 中核の PairingCodeService.Create の差し替え。answers を前から順に返す（Error なら失敗にする）
const fake = vi.hoisted(() => {
  const state = { answers: [] as Array<{ code: string; expiresAt: number } | Error>, calls: 0 };
  return {
    state,
    service: {
      Create: () => {
        state.calls += 1;
        const answer = state.answers.shift();
        if (answer === undefined) {
          return Promise.reject(new Error("答えを用意していない"));
        }
        return answer instanceof Error ? Promise.reject(answer) : Promise.resolve(answer);
      },
    },
  };
});

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", () => ({
  PairingCodeService: fake.service,
}));

const minuteMs = 60_000;
// コードの期限までの分（取り次ぎ役が作った時刻 + 10分）
const lifetimeMinutes = 10;
const lifetimeMs = lifetimeMinutes * minuteMs;
// 2026年12月9日 10:00（日本の時刻）
const start = Date.parse("2026-12-09T01:00:00Z");

beforeEach(() => {
  fake.state.answers = [];
  fake.state.calls = 0;
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval", "setTimeout", "clearTimeout", "Date"] });
  vi.setSystemTime(start);
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

// 中核の答えと TanStack Query の知らせ（setTimeout）を流しきる。時計は進めない
async function settle() {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(0);
  });
}

function renderPairing() {
  const { wrapper } = queryWrapper();
  return renderHook(() => usePairingCode(), { wrapper });
}

describe("minutesLeft", () => {
  it.each([
    { name: "ちょうど10分前は10分", left: lifetimeMs, want: lifetimeMinutes },
    { name: "9分と1ミリ秒前は切り上げて10分", left: lifetimeMs - minuteMs + 1, want: lifetimeMinutes },
    { name: "9分ちょうど前は9分", left: lifetimeMs - minuteMs, want: lifetimeMinutes - 1 },
    { name: "1ミリ秒前は1分", left: 1, want: 1 },
  ])("$name", ({ left, want }) => {
    expect(minutesLeft(start + left, start)).toBe(want);
  });
});

describe("formatPairingCode", () => {
  it("3けたずつ空ける", () => {
    expect(formatPairingCode("048291")).toBe("048 291");
  });
});

describe("usePairingCode", () => {
  it("押すと窓を開いてコードを作り、残りの分を1秒ごとに数え直し、期限が来たら作り直しを促す", async () => {
    fake.state.answers = [{ code: "048291", expiresAt: start + lifetimeMs }];
    const { result } = renderPairing();
    expect(result.current.open).toBe(false);

    act(() => {
      result.current.start();
    });
    expect(result.current.open).toBe(true);
    expect(result.current.view).toEqual({ kind: "creating" });
    await settle();
    expect(result.current.view).toEqual({
      kind: "issued",
      code: "048291",
      minutesLeft: lifetimeMinutes,
      recreated: false,
    });

    await act(async () => {
      await vi.advanceTimersByTimeAsync(minuteMs);
    });
    expect(result.current.view).toEqual({
      kind: "issued",
      code: "048291",
      minutesLeft: lifetimeMinutes - 1,
      recreated: false,
    });

    // 期限と等しい時刻で期限切れにする
    await act(async () => {
      await vi.advanceTimersByTimeAsync(lifetimeMs - minuteMs);
    });
    expect(result.current.view).toEqual({ kind: "expired" });
  });
});

describe("usePairingCode の作り直し・失敗・閉じる", () => {
  it("作り直すと、もう一度作らせて新しいコードを示す", async () => {
    const answers = [
      { code: "048291", expiresAt: start + lifetimeMs },
      { code: "731004", expiresAt: start + lifetimeMs },
    ];
    fake.state.answers = [...answers];
    const { result } = renderPairing();
    act(() => {
      result.current.start();
    });
    await settle();
    // 最初に作ったときは作り直したと示さず、作り直せたときだけデザインの「コードを作り直しました」を示す
    expect(result.current.view).toMatchObject({ kind: "issued", code: "048291", recreated: false });

    act(() => {
      result.current.recreate();
    });
    await settle();
    expect(result.current.view).toMatchObject({ kind: "issued", code: "731004", recreated: true });
    expect(fake.state.calls).toBe(answers.length);
  });

  it("作り直せなかったときは、作り直したとは示さずにその文を示す", async () => {
    fake.state.answers = [{ code: "048291", expiresAt: start + lifetimeMs }, appError("RESULT_UNKNOWN")];
    const { result } = renderPairing();
    act(() => {
      result.current.start();
    });
    await settle();
    act(() => {
      result.current.recreate();
    });
    await settle();
    expect(result.current.view).toMatchObject({
      kind: "failed",
      error: { title: "取り次ぎ役からコードが届きませんでした。" },
    });
  });

  it("作り直した後に閉じて開き直すと、作り直したとは示さない", async () => {
    fake.state.answers = [
      { code: "048291", expiresAt: start + lifetimeMs },
      { code: "731004", expiresAt: start + lifetimeMs },
      { code: "550123", expiresAt: start + lifetimeMs },
    ];
    const { result } = renderPairing();
    act(() => {
      result.current.start();
    });
    await settle();
    act(() => {
      result.current.recreate();
    });
    await settle();
    expect(result.current.view).toMatchObject({ code: "731004", recreated: true });
    act(() => {
      result.current.close();
    });
    act(() => {
      result.current.start();
    });
    await settle();
    expect(result.current.view).toMatchObject({ code: "550123", recreated: false });
  });

  it.each([
    { code: "RELAY_OFFLINE", title: "取り次ぎ役とつながっていないので、コードを作れません。" },
    { code: "DEVICE_LIMIT", title: "つなげるスマホは5台までです。" },
    { code: "RESULT_UNKNOWN", title: "取り次ぎ役からコードが届きませんでした。" },
    { code: "INVALID_INPUT", title: "このアプリの版では、取り次ぎ役がコードを作れません。" },
  ])("$code で作れなければ、その文を示す", async ({ code, title }) => {
    fake.state.answers = [appError(code)];
    const { result } = renderPairing();
    act(() => {
      result.current.start();
    });
    await settle();
    expect(result.current.view).toMatchObject({ kind: "failed", error: { title } });
  });

  it("閉じると窓を閉じ、次に開くときは作り直す", async () => {
    fake.state.answers = [
      { code: "048291", expiresAt: start + lifetimeMs },
      { code: "731004", expiresAt: start + lifetimeMs },
    ];
    const { result } = renderPairing();
    act(() => {
      result.current.start();
    });
    await settle();
    expect(result.current.view).toMatchObject({ kind: "issued", code: "048291" });

    act(() => {
      result.current.close();
    });
    expect(result.current.open).toBe(false);

    act(() => {
      result.current.start();
    });
    expect(result.current.view).toEqual({ kind: "creating" });
    await settle();
    expect(result.current.view).toMatchObject({ kind: "issued", code: "731004" });
  });
});

describe("usePairingCode のスマホがつながったとき", () => {
  const cases: Array<{
    name: string;
    // 開く前に届いた device_paired
    before?: string;
    // 開いた後に届いた device_paired
    after?: string;
    want: object;
  }> = [
    {
      name: "開いている間に届いたら、そのスマホの名前でつながったと示す",
      after: "Pixel 8",
      want: { kind: "paired", name: "Pixel 8" },
    },
    {
      name: "開く前に届いたものでは変えない",
      before: "iPad",
      want: { kind: "issued", code: "048291" },
    },
    {
      name: "開く前と後に届いたら、後のスマホの名前で示す",
      before: "iPad",
      after: "iPhone",
      want: { kind: "paired", name: "iPhone" },
    },
  ];
  for (const tt of cases) {
    it(tt.name, async () => {
      fake.state.answers = [{ code: "048291", expiresAt: start + lifetimeMs }];
      if (tt.before !== undefined) {
        addPairedDevice("d-before", tt.before);
      }
      const { result } = renderPairing();
      act(() => {
        result.current.start();
      });
      await settle();
      if (tt.after !== undefined) {
        const name = tt.after;
        act(() => {
          addPairedDevice("d-after", name);
        });
      }
      expect(result.current.view).toMatchObject(tt.want);
    });
  }

  it("つながった後に閉じて開き直すと、コードを作り直す", async () => {
    fake.state.answers = [
      { code: "048291", expiresAt: start + lifetimeMs },
      { code: "731004", expiresAt: start + lifetimeMs },
    ];
    const { result } = renderPairing();
    act(() => {
      result.current.start();
    });
    await settle();
    act(() => {
      addPairedDevice("d1", "Pixel 8");
    });
    expect(result.current.view).toEqual({ kind: "paired", name: "Pixel 8" });

    act(() => {
      result.current.close();
    });
    expect(result.current.open).toBe(false);
    act(() => {
      result.current.start();
    });
    await settle();
    expect(result.current.view).toMatchObject({ kind: "issued", code: "731004" });
  });

  it("閉じている間に届いても、窓は開かない", () => {
    const { result } = renderPairing();
    act(() => {
      addPairedDevice("d1", "Pixel 8");
    });
    expect(result.current.open).toBe(false);
    expect(fake.state.calls).toBe(0);
  });
});

// フックの ref を、開いた dialog と閉じた dialog の中のボタンに付けるだけの部品
function Probe({ dialogOpen }: { dialogOpen: boolean }) {
  const { pairedCloseRef } = usePairingCode();
  return (
    <dialog open={dialogOpen}>
      <button type="button" ref={pairedCloseRef}>
        閉じる
      </button>
    </dialog>
  );
}

describe("usePairingCode の閉じるへのフォーカス", () => {
  const cases = [
    { name: "開いている窓の中に出てきたら、閉じるへ移す", dialogOpen: true, wantFocused: true },
    { name: "閉じている窓の中では移さない", dialogOpen: false, wantFocused: false },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      const { wrapper } = queryWrapper();
      const { getByText } = render(<Probe dialogOpen={tt.dialogOpen} />, { wrapper });
      expect(document.activeElement === getByText("閉じる")).toBe(tt.wantFocused);
    });
  }
});
