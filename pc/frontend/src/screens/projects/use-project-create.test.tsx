import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ProjectField, ProjectFormValues } from "./project-fields";
import {
  answer,
  appError,
  heldAnswer,
  navigations,
  queryWrapper,
  resetFakes,
  serviceCalls,
  shownToasts,
} from "./project-fakes";
import { useProjectCreate } from "./use-project-create";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  ProjectService: (await import("./project-fakes")).fakeProjectService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./project-fakes")).fakeShowToast,
}));
vi.mock("@tanstack/react-router", async () => ({
  useNavigate: (await import("./project-fakes")).fakeUseNavigate,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const values: ProjectFormValues = {
  name: " 確率 ",
  description: "サイコロから",
  defaultRootTemplateId: "t1",
  defaultDeriveTemplateId: "",
  voice: "",
};

function renderCreate() {
  const { wrapper } = queryWrapper();
  return renderHook(() => useProjectCreate(), { wrapper });
}

async function submit(result: { current: ReturnType<typeof useProjectCreate> }, sent = values) {
  let field: ProjectField | undefined;
  await act(async () => {
    field = await result.current.submit(sent);
  });
  return field;
}

describe("useProjectCreate", () => {
  it("名前は入れたまま、選んでいない既定のテンプレートは null で作り、知らせてそのプロジェクトの画面を開く", async () => {
    answer("Create", { projectId: "new", revision: 1 });
    const { result } = renderCreate();

    const field = await submit(result);

    expect(field).toBeUndefined();
    expect(serviceCalls).toEqual([
      {
        op: "Create",
        request: {
          name: " 確率 ",
          description: "サイコロから",
          defaultRootTemplateId: "t1",
          defaultDeriveTemplateId: null,
          voice: null,
        },
      },
    ]);
    expect(shownToasts).toEqual(["「確率」を作りました。マップで「動画を作る」から始められます"]);
    expect(navigations).toEqual([{ to: "/projects/$projectId", params: { projectId: "new" } }]);
    expect(result.current.error).toBeNull();
  });

  it("選んだ声は、その声の参照のまま送る", async () => {
    answer("Create", { projectId: "new", revision: 1 });
    const { result } = renderCreate();

    await submit(result, { ...values, voice: "voxcpm2:my-voice" });

    expect(serviceCalls).toMatchObject([{ op: "Create", request: { voice: "voxcpm2:my-voice" } }]);
  });

  it("答えを待っている間は送っている印を出し、答えが来たら消す", async () => {
    const held = heldAnswer();
    answer("Create", held.promise);
    const { result } = renderCreate();

    let sending: Promise<ProjectField | undefined> | null = null;
    act(() => {
      sending = result.current.submit(values);
    });
    await waitFor(() => {
      expect(result.current.pending).toBe(true);
    });
    expect(shownToasts).toEqual([]);
    expect(navigations).toEqual([]);

    await act(async () => {
      held.resolve({ projectId: "new", revision: 1 });
      await sending;
    });

    await waitFor(() => {
      expect(result.current.pending).toBe(false);
    });
    expect(shownToasts).toEqual(["「確率」を作りました。マップで「動画を作る」から始められます"]);
  });

  it("答えが空なら、知らせも移りもしない", async () => {
    const { result } = renderCreate();

    await submit(result);

    expect(shownToasts).toEqual([]);
    expect(navigations).toEqual([]);
  });
});

describe("useProjectCreate の失敗", () => {
  const cases: Array<{ name: string; code: string; wantField: ProjectField | undefined }> = [
    { name: "名前のコードなら、誤りを持って名前の欄を返す", code: "PROJECT_INVALID_NAME", wantField: "name" },
    { name: "説明のコードなら、説明の欄を返す", code: "PROJECT_INVALID_DESCRIPTION", wantField: "description" },
    {
      name: "元の動画の既定のコードなら、その欄を返す",
      code: "PROJECT_INVALID_DEFAULT_ROOT_TEMPLATE_ID",
      wantField: "defaultRootTemplate",
    },
    { name: "声のコードなら、声の欄を返す", code: "PROJECT_INVALID_VOICE", wantField: "voice" },
    { name: "ほかのコードなら、誤りを持って欄は返さない（Banner に出す）", code: "INTERNAL", wantField: undefined },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const error = appError(tt.code);
      answer("Create", error);
      const { result } = renderCreate();

      let field: ProjectField | undefined;
      await act(async () => {
        field = await result.current.submit(values);
      });

      expect(field).toBe(tt.wantField);
      expect(result.current.error).toBe(error);
      expect(shownToasts).toEqual([]);
      expect(navigations).toEqual([]);

      // 送る前の検査に落ちたときは、前の誤りを消す
      act(() => {
        result.current.clearError();
      });
      expect(result.current.error).toBeNull();
    });
  }
});
