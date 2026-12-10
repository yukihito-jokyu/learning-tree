import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useVideoInstructFix } from "./use-video-instruct-fix";
import type { InstructFixOptions } from "./use-video-instruct-fix";
import { resetVideoFixDraft } from "./video-fix-draft";
import { answerNext, appError, queryWrapper, resetFixFakes, sentCalls, sentIds, shownToasts } from "./video-fix-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails", async () => ({
  VideoService: (await import("./video-fix-fakes")).fakeVideoService,
  RequestService: (await import("./video-fix-fakes")).fakeRequestService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./video-fix-fakes")).fakeShowToast,
}));

beforeEach(() => {
  resetFixFakes();
  resetVideoFixDraft();
});
afterEach(cleanup);

function renderInstruct(overrides: Partial<InstructFixOptions> = {}) {
  const options: InstructFixOptions = {
    projectId: "p1",
    video: { id: "v1", title: "第1回" },
    unsaved: false,
    onStart: vi.fn<() => void>(),
    onFailed: vi.fn<(error: unknown) => void>(),
    openQueue: vi.fn<() => void>(),
    onRequested: vi.fn<() => void>(),
    ...overrides,
  };
  const view = renderHook(() => useVideoInstructFix(options), { wrapper: queryWrapper() });
  return { ...view, options };
}

type Instruct = ReturnType<typeof useVideoInstructFix>;

function write(result: { current: Instruct }, value: string) {
  act(() => {
    result.current.changeInstruction(value);
  });
}

async function request(result: { current: Instruct }) {
  await act(async () => {
    await result.current.request();
  });
}

describe("useVideoInstructFix", () => {
  it("空なら送らずに欄に誤りを出す", async () => {
    const { result } = renderInstruct();
    await request(result);
    expect(result.current.instructionError).toBe("直したいことを入れてください。");
    expect(sentCalls("Create")).toEqual([]);
  });

  it("場面の欄で直した文を保存していない間は頼めない", async () => {
    const { result } = renderInstruct({ unsaved: true });
    write(result, "図を大きく");
    expect(result.current.blockedText).toBe("直した文を保存してから頼んでください。");
    await request(result);
    expect(sentCalls("Create")).toEqual([]);
  });

  it("頼むと指示での手直しを作り、知らせて動画の画面へ戻る", async () => {
    const { result, options } = renderInstruct();
    write(result, "図を大きくしてください。");
    await request(result);
    expect(sentCalls("Create")).toEqual([
      expect.objectContaining({
        kind: "instruct_fix",
        projectId: "p1",
        videoId: "v1",
        instruction: "図を大きくしてください。",
        agent: null,
      }),
    ]);
    expect(shownToasts).toEqual([{ message: "「第1回」の手直しを作成キューに入れました", action: "キューを見る" }]);
    expect(options.onRequested).toHaveBeenCalledOnce();
    expect(result.current.instruction).toBe("");
  });

  it("断られたら画面の上の帯へ渡し、直したいことを残す", async () => {
    const { result, options } = renderInstruct();
    const error = appError("REQUEST_INVALID_MODEL");
    answerNext(error);
    write(result, "図を大きく");
    await request(result);
    expect(options.onFailed).toHaveBeenCalledWith(error);
    expect(result.current.instruction).toBe("図を大きく");
  });

  it("直したいことの形の誤りは、欄の下に出す", async () => {
    const { result, options } = renderInstruct();
    answerNext(appError("REQUEST_INVALID_INSTRUCTION"));
    write(result, "図を大きく");
    await request(result);
    expect(result.current.instructionError).toBe("前後の空白を除いて、1文字以上4000文字以下で入れてください。");
    expect(options.onFailed).not.toHaveBeenCalled();
  });

  it("直したいことは、画面を開き直しても残る", () => {
    const first = renderInstruct();
    write(first.result, "図を大きく");
    first.unmount();
    const second = renderInstruct();
    expect(second.result.current.instruction).toBe("図を大きく");
  });

  it("送れたか分からなかった後に直したいことを変えて頼み、前の依頼が入っていたら、今の直したいことを残して画面に残る", async () => {
    const { result, options } = renderInstruct();
    answerNext(appError("RESULT_UNKNOWN"), { requestId: "rq", videoId: "v1", duplicate: true });
    write(result, "図を大きく");
    await request(result);
    write(result, "説明を短く");
    await request(result);
    const [first, second] = sentIds("Create");
    expect(second).toBe(first);
    expect(shownToasts).toEqual([
      {
        message: "前に送った「第1回」の手直しが入っていました。今の直したいことはまだ送っていません",
        action: "キューを見る",
      },
    ]);
    expect(result.current.instruction).toBe("説明を短く");
    expect(options.onRequested).not.toHaveBeenCalled();
    await request(result);
    expect(sentIds("Create")[2]).not.toBe(first);
  });

  it.each([
    { code: "INTERNAL", renewed: false },
    { code: "UNKNOWN_CODE", renewed: false },
    { code: "REQUEST_INVALID_INSTRUCTION", renewed: true },
    { code: "AGENT_OFFLINE", renewed: true },
  ])("$code で断られたら、client_request_id を作り直すか（$renewed）", async ({ code, renewed }) => {
    const { result } = renderInstruct();
    answerNext(appError(code));
    write(result, "図を大きく");
    await request(result);
    await request(result);
    const [first, second] = sentIds("Create");
    expect(second !== first).toBe(renewed);
  });

  it("送れたか分からなければ次も同じ client_request_id で頼み、PC が断ったら次は作り直す", async () => {
    const { result } = renderInstruct();
    answerNext(appError("RESULT_UNKNOWN"), appError("STATE_CONFLICT"));
    write(result, "図を大きく");
    await request(result);
    await request(result);
    await request(result);
    const [first, second, third] = sentIds("Create");
    expect(second).toBe(first);
    expect(third).not.toBe(second);
  });
});
