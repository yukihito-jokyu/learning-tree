import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ProjectField, ProjectFormValues } from "./project-fields";
import { answer, appError, project, queryWrapper, resetFakes, serviceCalls, shownToasts } from "./project-fakes";
import { useProjectEdit } from "./use-project-edit";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  ProjectService: (await import("./project-fakes")).fakeProjectService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./project-fakes")).fakeShowToast,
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

function renderEdit(closed: string[]) {
  const { wrapper } = queryWrapper();
  return renderHook(
    () =>
      useProjectEdit(project({ id: "p1", revision: 4 }), () => {
        closed.push("closed");
      }),
    { wrapper },
  );
}

async function submit(result: { current: ReturnType<typeof useProjectEdit> }) {
  let field: ProjectField | undefined;
  await act(async () => {
    field = await result.current.submit(values);
  });
  return field;
}

describe("useProjectEdit", () => {
  it("開いたときの版で直し、保存できたら知らせて閉じる", async () => {
    answer("Update", { revision: 5 });
    const closed: string[] = [];
    const { result } = renderEdit(closed);

    const field = await submit(result);

    expect(field).toBeUndefined();
    expect(serviceCalls).toEqual([
      {
        op: "Update",
        request: {
          projectId: "p1",
          name: " 確率 ",
          description: "サイコロから",
          defaultRootTemplateId: "t1",
          defaultDeriveTemplateId: null,
          expectedRevision: 4,
        },
      },
    ]);
    expect(shownToasts).toEqual(["保存しました"]);
    expect(closed).toEqual(["closed"]);
  });
});

describe("useProjectEdit の失敗", () => {
  const cases: Array<{ name: string; code: string; wantField: ProjectField | undefined }> = [
    { name: "名前のコードなら、誤りを持って名前の欄を返す", code: "PROJECT_INVALID_NAME", wantField: "name" },
    { name: "説明のコードなら、説明の欄を返す", code: "PROJECT_INVALID_DESCRIPTION", wantField: "description" },
    {
      name: "元の動画の既定のコードなら、その欄を返す",
      code: "PROJECT_INVALID_DEFAULT_ROOT_TEMPLATE_ID",
      wantField: "defaultRootTemplate",
    },
    {
      name: "ほかのコードなら、誤りを持って欄は返さない（Banner に出す）",
      code: "REVISION_CONFLICT",
      wantField: undefined,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const closed: string[] = [];
      const error = appError(tt.code);
      answer("Update", error);
      const { result } = renderEdit(closed);

      let field: ProjectField | undefined;
      await act(async () => {
        field = await result.current.submit(values);
      });

      expect(field).toBe(tt.wantField);
      expect(result.current.error).toBe(error);
      expect(shownToasts).toEqual([]);
      expect(closed).toEqual([]);

      // 送る前の検査に落ちたときは、前の誤りを消す
      act(() => {
        result.current.clearError();
      });
      expect(result.current.error).toBeNull();
    });
  }
});
