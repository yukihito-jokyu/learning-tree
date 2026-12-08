import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoCreateField } from "./video-create-fields";
import type { VideoCreateValues } from "./use-video-create-form";
import {
  answerCreate,
  appError,
  createdRequests,
  navigations,
  project,
  queryWrapper,
  resetFakes,
  shownToasts,
  toastActions,
} from "./video-fakes";
import { useVideoCreate } from "./use-video-create";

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

const values: VideoCreateValues = {
  title: " 第6回 bytes ",
  description: "Buffer の使い方",
  templateId: "t1",
  agent: "codex",
  model: "gpt-6.2-astra",
};

function renderCreate() {
  const closed: string[] = [];
  const { wrapper } = queryWrapper();
  const view = renderHook(
    () =>
      useVideoCreate(project(), () => {
        closed.push("closed");
      }),
    { wrapper },
  );
  const submit = async () => {
    let field: VideoCreateField | undefined;
    await act(async () => {
      field = await view.result.current.submit(values);
    });
    return field;
  };
  return { ...view, closed, submit };
}

describe("useVideoCreate", () => {
  it("元の動画として頼み、作成キューに入れたことを「キューを見る」付きで知らせて閉じる", async () => {
    answerCreate({ requestId: "r9", videoId: "v9" });
    const { submit, closed } = renderCreate();

    const field = await submit();

    expect(field).toBeUndefined();
    expect(createdRequests).toEqual([
      {
        kind: "root",
        projectId: "p1",
        ...values,
        parentVideoId: "",
        cutTimeMs: null,
        term: "",
        videoId: "",
        instruction: "",
      },
    ]);
    expect(shownToasts).toEqual([{ message: "「第6回 bytes」を作成キューに入れました", action: "キューを見る" }]);
    expect(closed).toEqual(["closed"]);

    toastActions[0]?.();
    expect(navigations).toEqual([{ to: "/queue" }]);
  });

  const failures: Array<{ name: string; code: string; wantField: VideoCreateField | undefined }> = [
    { name: "題のコードなら、誤りを持って題の欄を返す", code: "VIDEO_INVALID_TITLE", wantField: "title" },
    { name: "解説する内容のコードなら、その欄を返す", code: "REQUEST_INVALID_DESCRIPTION", wantField: "description" },
    { name: "テンプレートのコードなら、その欄を返す", code: "REQUEST_INVALID_TEMPLATE_ID", wantField: "template" },
    { name: "作成の AI のコードなら、その欄を返す", code: "REQUEST_INVALID_AGENT", wantField: "agent" },
    { name: "ほかのコードなら、誤りを持って欄は返さない（Banner に出す）", code: "INTERNAL", wantField: undefined },
  ];

  for (const tt of failures) {
    it(tt.name, async () => {
      const error = appError(tt.code);
      answerCreate(error);
      const { result, submit, closed } = renderCreate();

      const field = await submit();

      expect(field).toBe(tt.wantField);
      expect(result.current.error).toBe(error);
      expect(shownToasts).toEqual([]);
      expect(closed).toEqual([]);

      act(() => {
        result.current.clearError();
      });
      expect(result.current.error).toBeNull();
    });
  }
});
