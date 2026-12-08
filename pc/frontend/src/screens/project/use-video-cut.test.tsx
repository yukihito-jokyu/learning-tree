import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoCutField } from "./video-cut-fields";
import type { VideoCutValues } from "./use-video-cut-form";
import {
  answerCreate,
  appError,
  createdRequests,
  navigations,
  queryWrapper,
  resetFakes,
  shownToasts,
  toastActions,
} from "./video-fakes";
import { useVideoCut } from "./use-video-cut";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  RequestService: (await import("./video-fakes")).fakeRequestService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./video-fakes")).fakeShowToast,
}));
vi.mock("@tanstack/react-router", async () => ({
  useNavigate: (await import("./video-fakes")).fakeUseNavigate,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const values: VideoCutValues = {
  term: " io.Copy ",
  cutTimeMs: 3000,
  templateId: "d1",
  agent: "codex",
  model: null,
};

function renderCut() {
  const closed: string[] = [];
  const { wrapper } = queryWrapper();
  const view = renderHook(
    () =>
      useVideoCut(
        { projectId: "p1", videoId: "v1", durationMs: 60_000 },
        {
          onClose: () => {
            closed.push("closed");
          },
          onParentChanged: () => {
            closed.push("parentChanged");
          },
        },
      ),
    { wrapper },
  );
  const submit = async () => {
    let field: VideoCutField | undefined;
    await act(async () => {
      field = await view.result.current.submit(values);
    });
    return field;
  };
  return { ...view, closed, submit };
}

describe("useVideoCut", () => {
  it("派生として切り出し元と時刻と用語を頼み、作成キューに入れたことを「キューを見る」付きで知らせて閉じる", async () => {
    answerCreate({ requestId: "r9", videoId: "v9" });
    const { submit, closed } = renderCut();

    const field = await submit();

    expect(field).toBeUndefined();
    expect(createdRequests).toEqual([
      {
        kind: "derive",
        projectId: "p1",
        templateId: "d1",
        title: "",
        description: "",
        parentVideoId: "v1",
        cutTimeMs: 3000,
        term: " io.Copy ",
        videoId: "",
        instruction: "",
        agent: "codex",
        model: null,
      },
    ]);
    expect(shownToasts).toEqual([{ message: "「io.Copy」の派生を作成キューに入れました", action: "キューを見る" }]);
    expect(closed).toEqual(["closed"]);

    toastActions[0]?.();
    expect(navigations).toEqual([{ to: "/queue" }]);
  });

  const failures: Array<{ name: string; code: string; wantField: VideoCutField | undefined }> = [
    { name: "用語のコードなら、誤りを持って用語の欄を返す", code: "VIDEO_INVALID_TERM", wantField: "term" },
    { name: "時刻のコードなら、時刻の欄を返す", code: "VIDEO_INVALID_CUT_TIME_MS", wantField: "time" },
    { name: "テンプレートのコードなら、その欄を返す", code: "REQUEST_INVALID_TEMPLATE_ID", wantField: "template" },
    { name: "作成の AI のコードなら、その欄を返す", code: "REQUEST_INVALID_AGENT", wantField: "agent" },
    { name: "モデルのコードなら、その欄を返す", code: "REQUEST_INVALID_MODEL", wantField: "model" },
    { name: "ほかのコードなら、誤りを持って欄は返さない（Banner に出す）", code: "INTERNAL", wantField: undefined },
  ];
  it.each(failures)("$name。閉じず、知らせない", async ({ code, wantField }) => {
    answerCreate(appError(code));
    const { submit, closed, result } = renderCut();

    const field = await submit();

    expect(field).toBe(wantField);
    expect(result.current.error).toEqual(appError(code));
    expect(shownToasts).toEqual([]);
    expect(closed).toEqual([]);
  });

  const changed = ["STATE_CONFLICT", "VIDEO_NOT_FOUND"];
  it.each(changed)("%s なら切り出し元が変わったとして閉じ、誤りは持たず、完了の知らせも出さない", async (code) => {
    answerCreate(appError(code));
    const { submit, closed, result } = renderCut();

    const field = await submit();

    expect(field).toBeUndefined();
    expect(result.current.error).toBeNull();
    expect(shownToasts).toEqual([]);
    expect(closed).toEqual(["parentChanged"]);
  });
});
