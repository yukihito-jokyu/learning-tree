import { useQuery } from "@tanstack/react-query";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { requestListQueryOptions } from "../../queries/request";
import { videoListQueryOptions } from "../../queries/video";
import { resetVideoFixDraft } from "./video-fix-draft";
import {
  answerLater,
  answerNext,
  appError,
  fixCalls,
  queryWrapper,
  resetFixFakes,
  sentCalls,
  sentIds,
  shownToasts,
} from "./video-fix-fakes";
import { useVideoFix } from "./use-video-fix";
import type { VideoFixOptions } from "./use-video-fix";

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

async function renderFix(overrides: Partial<VideoFixOptions> = {}) {
  const options: VideoFixOptions = {
    video: { id: "v1", title: "第1回" },
    openQueue: vi.fn<() => void>(),
    ...overrides,
  };
  const view = renderHook(() => useVideoFix(options), { wrapper: queryWrapper() });
  await waitFor(() => {
    expect(view.result.current.status).toBe("success");
  });
  return { ...view, options };
}

type Fix = ReturnType<typeof useVideoFix>;

function fieldKey(fix: Fix, label: string, scene = 0): string {
  const field = fix.scenes[scene]?.fields.find((f) => f.label === label);
  if (field === undefined) {
    throw new Error(`no field ${label}`);
  }
  return field.key;
}

function edit(result: { current: Fix }, label: string, value: string, scene = 0) {
  act(() => {
    result.current.change(fieldKey(result.current, label, scene), value);
  });
}

async function save(result: { current: Fix }) {
  await act(async () => {
    await result.current.save();
  });
}

// 保存の後に読み直したときの、中身を読んだ回数（開いたときと読み直し）
const readsAfterReread = 2;

function callCount(op: string): number {
  return fixCalls.filter((call) => call.op === op).length;
}

// 作成キューと動画の一覧も画面に出ている形で手直しのフックを動かす（読み直されたかを、読んだ回数で見る）
async function renderFixWithLists() {
  const options: VideoFixOptions = { video: { id: "v1", title: "第1回" }, openQueue: vi.fn<() => void>() };
  const view = renderHook(
    () => {
      useQuery(requestListQueryOptions());
      useQuery(videoListQueryOptions("p1"));
      return useVideoFix(options);
    },
    { wrapper: queryWrapper() },
  );
  await waitFor(() => {
    expect(view.result.current.status).toBe("success");
    expect(callCount("ListQueue")).toBe(1);
    expect(callCount("List")).toBe(1);
  });
  return view;
}

function readCount(): number {
  return fixCalls.filter((call) => call.op === "ListFixContent").length;
}

describe("useVideoFix の場面の欄", () => {
  it("場面ごとに文字・コード・ナレーションの欄を並べ、種類ごとに番号を付ける", async () => {
    const { result } = await renderFix();
    expect(result.current.scenes.map((s) => s.label)).toEqual(["場面 1", "場面 2"]);
    expect(result.current.scenes[0]?.fields.map((f) => [f.label, f.multiline, f.value])).toEqual([
      ["文字 1", false, "はじめに"],
      ["コード 1", true, "x := 1"],
      ["ナレーション 1", true, "最初の文です。"],
    ]);
  });

  it("ナレーションを直した場面に、声を作り直すことを示す", async () => {
    const { result } = await renderFix();
    edit(result, "ナレーション 1", "直した文です。");
    expect(result.current.scenes[0]?.remakesVoice).toBe(true);
    expect(result.current.scenes[1]?.remakesVoice).toBe(false);
    expect(result.current.unsaved).toBe(true);
  });

  it("ナレーションの改行は除き、コードの改行は残す", async () => {
    const { result } = await renderFix();
    edit(result, "ナレーション 1", "前の文。\n次の文。");
    edit(result, "コード 1", "x := 1\ny := 2");
    expect(result.current.scenes[0]?.fields.map((f) => f.value)).toEqual([
      "はじめに",
      "x := 1\ny := 2",
      "前の文。次の文。",
    ]);
  });

  it("直した文を空にすると欄に誤りを出し、送らない", async () => {
    const { result } = await renderFix();
    edit(result, "文字 1", "  ");
    expect(result.current.scenes[0]?.fields[0]?.error).toBe("空にはできません。1文字以上入れてください。");
    await save(result);
    expect(sentCalls("Update")).toEqual([]);
  });
});

describe("useVideoFix の保存", () => {
  it("直したところだけを読んだときの内容の版と送り、知らせて読み直す", async () => {
    const { result } = await renderFix();
    edit(result, "文字 1", "序", 1);
    await save(result);
    expect(sentIds("Update")).toHaveLength(1);
    expect(sentCalls("Update")).toEqual([
      expect.objectContaining({
        videoId: "v1",
        expectedContentRevision: 2,
        edits: [{ sceneId: "body", target: "text", elementId: "0:dd", value: "序" }],
      }),
    ]);
    expect(shownToasts).toEqual([{ message: "「第1回」の手直しを保存しました" }]);
    await waitFor(() => {
      expect(readCount()).toBe(readsAfterReread);
    });
    expect(result.current.unsaved).toBe(false);
    expect(result.current.banner).toBeUndefined();
  });

  it("ナレーションを直したら、声の作り直しを作成キューに入れたことを「キューを見る」付きで知らせる", async () => {
    const { result } = await renderFix();
    answerNext({ contentRevision: 3, requestId: "rq" });
    edit(result, "ナレーション 1", "直した文です。");
    await save(result);
    expect(shownToasts).toEqual([
      { message: "「第1回」の手直しを保存し、声の作り直しを作成キューに入れました", action: "キューを見る" },
    ]);
  });

  it("送れたか分からなければ、読み直して確かめるよう示し、次も同じ client_request_id で送る", async () => {
    const { result } = await renderFix();
    answerNext(appError("RESULT_UNKNOWN"));
    edit(result, "文字 1", "序");
    await save(result);
    expect(result.current.banner?.title).toBe("保存できたか分かりません。");
    await save(result);
    const [first, second] = sentIds("Update");
    expect(second).toBe(first);
  });

  it("送りかけの client_request_id は、画面を開き直しても残る", async () => {
    const first = await renderFix();
    answerNext(appError("RESULT_UNKNOWN"));
    edit(first.result, "文字 1", "序");
    await save(first.result);
    first.unmount();
    const second = await renderFix();
    edit(second.result, "文字 1", "序");
    await save(second.result);
    const [a, b] = sentIds("Update");
    expect(b).toBe(a);
  });

  it("内容の版が違えば、動画が変わったと示して読み直し、次は新しい client_request_id で送る", async () => {
    const { result } = await renderFix();
    answerNext(appError("REVISION_CONFLICT"));
    edit(result, "文字 1", "序");
    await save(result);
    expect(result.current.banner?.title).toBe("動画が変わりました。");
    await waitFor(() => {
      expect(readCount()).toBe(readsAfterReread);
    });
    await save(result);
    const [first, second] = sentIds("Update");
    expect(second).not.toBe(first);
  });

  it("前の声の作り直しの写しが残って断られたら、PCアプリを開き直すよう示す", async () => {
    const { result } = await renderFix();
    answerNext(appError("STATE_CONFLICT", "failed"));
    edit(result, "文字 1", "序");
    await save(result);
    expect(result.current.banner?.title).toBe("前の声の作り直しを戻せていません。");
  });

  it("進行中の依頼で断られたら、依頼が進んでいると示す", async () => {
    const { result } = await renderFix();
    answerNext(appError("STATE_CONFLICT", "ready"));
    edit(result, "文字 1", "序");
    await save(result);
    expect(result.current.banner?.title).toBe("この動画の依頼が進んでいます。");
  });

  it("直したいことを頼んで断られたら、画面の上の帯に「頼んで」の文で示す", async () => {
    const { result } = await renderFix();
    act(() => {
      result.current.failRequest(appError("REQUEST_INVALID_MODEL"));
    });
    expect(result.current.banner?.title).toBe("PCの設定の既定のモデルが使えません。");
    act(() => {
      result.current.failRequest(appError("AGENT_OFFLINE"));
    });
    expect(result.current.banner?.description).toBe("PCで作成のAIをつないでから、もう一度頼んでください。");
  });

  it("PC とつながっていなければ、送れないことと設定を示す", async () => {
    const { result } = await renderFix();
    answerNext(appError("PC_OFFLINE"));
    edit(result, "文字 1", "序");
    await save(result);
    expect(result.current.banner).toMatchObject({ title: "PCとつながっていません。", settings: true });
  });
});

describe("useVideoFix の読み直しと送りかけ", () => {
  it("声の作り直しを作成キューに入れたら、作成キューと動画の一覧も読み直す", async () => {
    const { result } = await renderFixWithLists();
    answerNext({ contentRevision: 3, requestId: "rq" });
    edit(result, "ナレーション 1", "直した文です。");
    await save(result);
    await waitFor(() => {
      expect(callCount("ListQueue")).toBe(readsAfterReread);
      expect(callCount("List")).toBe(readsAfterReread);
    });
  });

  it("文字だけの保存では、作成キューと動画の一覧を読み直さない", async () => {
    const { result } = await renderFixWithLists();
    edit(result, "文字 1", "序");
    await save(result);
    await waitFor(() => {
      expect(readCount()).toBe(readsAfterReread);
    });
    expect(callCount("ListQueue")).toBe(1);
    expect(callCount("List")).toBe(1);
  });

  it("保存を待っている間にほかの欄を直すと、保存できた後もその文が残り、送った欄は空く", async () => {
    const { result } = await renderFix();
    const answer = answerLater();
    edit(result, "文字 1", "序", 1);
    let saving: Promise<void> = Promise.resolve();
    act(() => {
      saving = result.current.save();
    });
    edit(result, "ナレーション 1", "直した文です。");
    await act(async () => {
      answer({ contentRevision: 3, requestId: null });
      await saving;
    });
    await waitFor(() => {
      expect(readCount()).toBe(readsAfterReread);
    });
    expect(result.current.scenes[0]?.fields[2]?.value).toBe("直した文です。");
    expect(result.current.scenes[1]?.fields[0]?.value).toBe("本文");
  });

  it("保存を待っている間に送った欄を直し続けたら、その文は残る", async () => {
    const { result } = await renderFix();
    const answer = answerLater();
    edit(result, "文字 1", "序", 1);
    let saving: Promise<void> = Promise.resolve();
    act(() => {
      saving = result.current.save();
    });
    edit(result, "文字 1", "序章", 1);
    await act(async () => {
      answer({ contentRevision: 3, requestId: null });
      await saving;
    });
    expect(result.current.scenes[1]?.fields[0]?.value).toBe("序章");
  });

  it("直した文は、画面を開き直しても残る", async () => {
    const first = await renderFix();
    edit(first.result, "文字 1", "序");
    first.unmount();
    const second = await renderFix();
    expect(second.result.current.scenes[0]?.fields[0]?.value).toBe("序");
    expect(second.result.current.unsaved).toBe(true);
  });

  it("PC の表に無い誤り（INTERNAL）では、次も同じ client_request_id で送る", async () => {
    const { result } = await renderFix();
    answerNext(appError("INTERNAL"));
    edit(result, "文字 1", "序");
    await save(result);
    await save(result);
    const [first, second] = sentIds("Update");
    expect(second).toBe(first);
  });
});
