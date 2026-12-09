import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answer, appError, project, queryWrapper, resetFakes, serviceCalls, shownToasts } from "./project-fakes";
import { useProjectDelete } from "./use-project-delete";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  ProjectService: (await import("./project-fakes")).fakeProjectService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./project-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

const target = project({ id: "p1", name: "線形代数" });
// 削除できたことを見ない場面の onDeleted
const ignored: string[] = [];
const ignoreDeleted = () => {
  ignored.push("deleted");
};

async function renderDelete() {
  const deleted: string[] = [];
  const { wrapper } = queryWrapper();
  const view = renderHook(
    () =>
      useProjectDelete(target, () => {
        deleted.push("deleted");
      }),
    { wrapper },
  );
  await waitFor(() => {
    expect(view.result.current.counting).toBe(false);
  });
  return { ...view, deleted };
}

describe("useProjectDelete の本数", () => {
  it("開くと一緒に消える本数を数え、数えるまでは「削除する」を押せない", async () => {
    answer("PreviewDelete", { rootCount: 2, derivedCount: 3 });
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useProjectDelete(target, ignoreDeleted), { wrapper });

    expect(result.current.counting).toBe(true);
    expect(result.current.confirmDisabled).toBe(true);
    await waitFor(() => {
      expect(result.current.counts).toEqual({ rootCount: 2, derivedCount: 3 });
    });
    expect(result.current.confirmDisabled).toBe(false);
    expect(serviceCalls).toEqual([{ op: "PreviewDelete", request: { projectId: "p1" } }]);
  });

  it("数えられなければ、本数を出さずに誤りを Banner に出し、「削除する」を押せない", async () => {
    answer("PreviewDelete", appError("PROJECT_NOT_FOUND"));
    const { result } = await renderDelete();

    expect(result.current.counts).toBeUndefined();
    expect(result.current.bannerText).toEqual({
      title: "プロジェクトが見つかりませんでした。",
      description: "プロジェクトの一覧から選び直してください。",
    });
    expect(result.current.confirmDisabled).toBe(true);
  });
});

describe("useProjectDelete の削除", () => {
  const cases: Array<{
    name: string;
    answer: unknown;
    wantDeleted: string[];
    wantToasts: string[];
    wantBlocked: boolean;
    wantBanner: { title: string; description: string } | null;
  }> = [
    {
      name: "消せたら知らせて onDeleted を呼ぶ",
      answer: { deleting: false },
      wantDeleted: ["deleted"],
      wantToasts: ["「線形代数」を削除しました"],
      wantBlocked: false,
      wantBanner: null,
    },
    {
      name: "公開中だったので削除中になったら、動画を非公開にしてから消えることを知らせて onDeleted を呼ぶ",
      answer: { deleting: true },
      wantDeleted: ["deleted"],
      wantToasts: ["「線形代数」を削除しています。YouTube の動画を非公開にし終えたら消えます"],
      wantBlocked: false,
      wantBanner: null,
    },
    {
      name: "依頼があって断られたら、理由と次の一手を Banner に出し、「削除する」を押せなくする",
      answer: appError("STATE_CONFLICT"),
      wantDeleted: [],
      wantToasts: [],
      wantBlocked: true,
      wantBanner: {
        title: "作成キューに待ちか作成中の依頼があるので削除できません。",
        description: "依頼が終わるか取り消してから、もう一度お試しください。",
      },
    },
    {
      name: "ほかの誤りは Banner に出し、もう一度押せる",
      answer: appError("INTERNAL"),
      wantDeleted: [],
      wantToasts: [],
      wantBlocked: false,
      wantBanner: { title: "読み込めませんでした。", description: "アプリを起動し直してください。" },
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answer("PreviewDelete", { rootCount: 0, derivedCount: 0 });
      answer("Delete", tt.answer);
      const { result, deleted } = await renderDelete();

      act(() => {
        result.current.confirm();
      });
      await waitFor(() => {
        expect(result.current.pending).toBe(false);
      });

      expect(serviceCalls.at(-1)).toEqual({ op: "Delete", request: { projectId: "p1" } });
      expect(deleted).toEqual(tt.wantDeleted);
      expect(shownToasts).toEqual(tt.wantToasts);
      expect(result.current.blocked).toBe(tt.wantBlocked);
      expect(result.current.confirmDisabled).toBe(tt.wantBlocked);
      expect(result.current.bannerText).toEqual(tt.wantBanner);
    });
  }
});
