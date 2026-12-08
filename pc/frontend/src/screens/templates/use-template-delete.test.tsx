import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { TemplateResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answer, appError, queryWrapper, resetFakes, serviceCalls, shownToasts, template } from "./template-fakes";
import type { TemplateKind } from "./template-fields";
import { pickTemplate } from "./templates-search";
import { useTemplateDelete } from "./use-template-delete";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  TemplateService: (await import("./template-fakes")).fakeTemplateService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./template-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

type Delete = ReturnType<typeof useTemplateDelete>;

// 種類の切り替えと、画面に出している種類の一覧の行（フォーカスの行き先）と、開いている間の確かめ（最初のボタンが「やめる」）だけを置く
function renderDelete(templates: readonly TemplateResponse[], initialKind: TemplateKind = "root") {
  const deleted: string[] = [];
  const latest: { current: Delete | null } = { current: null };
  function Harness({ kind }: { kind: TemplateKind }) {
    latest.current = useTemplateDelete({
      templates,
      kind,
      onDeleted: (t) => {
        deleted.push(t.id);
      },
    });
    const { rootRef, deleting } = latest.current;
    return (
      <div ref={rootRef}>
        <input type="radio" name="template-kind" aria-label="元の動画用" checked={kind === "root"} readOnly />
        <input type="radio" name="template-kind" aria-label="派生用" checked={kind === "derive"} readOnly />
        {templates
          .filter((t) => t.kind === kind)
          .map((t) => (
            <button key={t.id} type="button" data-template-id={t.id}>
              行{t.id}
            </button>
          ))}
        <button type="button">削除する</button>
        {deleting === null ? null : (
          <dialog open>
            <div ref={deleting.bodyRef}>
              <button type="button">やめる</button>
            </div>
          </dialog>
        )}
      </div>
    );
  }
  const view = render(<Harness kind={initialKind} />, { wrapper: queryWrapper().wrapper });
  // 一覧の読み直しなどで、画面に出している種類が替わる
  const showKind = (kind: TemplateKind) => {
    view.rerender(<Harness kind={kind} />);
  };
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  const deleting = () => {
    const current = hook().deleting;
    if (current === null) {
      throw new Error("確かめが開いていない");
    }
    return current;
  };
  // 「削除する」から確かめを開き、確かめの「削除する」を押して答えを待つ
  const openAndConfirm = async (target: TemplateResponse, name: string) => {
    screen.getByRole("button", { name: "削除する" }).focus();
    act(() => {
      hook().openDelete(target, name);
    });
    await act(async () => {
      deleting().confirm();
      await new Promise<void>((resolve) => {
        setTimeout(resolve, 0);
      });
    });
  };
  return { hook, deleting, deleted, openAndConfirm, showKind };
}

const first = template({ id: "a", name: "解説", state: "saved" });
const second = template({ id: "b", name: "短い解説", state: "saved" });
const derive = template({ id: "c", kind: "derive", name: "派生", state: "saved" });

describe("useTemplateDelete の消せたとき", () => {
  const cases: Array<{
    name: string;
    templates: TemplateResponse[];
    openName: string;
    wantToast: string;
    wantFocus: { role: "button" | "radio"; name: string };
  }> = [
    {
      name: "Toast を出して閉じ、同じ種類の次に選ばれる行へ移る",
      templates: [first, second, derive],
      openName: "解説",
      wantToast: "「解説」を削除しました",
      wantFocus: { role: "button", name: "行b" },
    },
    {
      name: "同じ種類が残らなければ種類の切り替えへ移る。名前が空なら（名前なし）と呼ぶ",
      templates: [first, derive],
      openName: " ",
      wantToast: "「（名前なし）」を削除しました",
      wantFocus: { role: "radio", name: "元の動画用" },
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answer("Delete", null);
      const { hook, deleted, openAndConfirm } = renderDelete(tt.templates);

      await openAndConfirm(first, tt.openName);

      expect(serviceCalls).toEqual([{ op: "Delete", request: { templateId: "a" } }]);
      expect(shownToasts).toEqual([tt.wantToast]);
      expect(deleted).toEqual(["a"]);
      expect(hook().deleting).toBeNull();
      expect(document.activeElement).toBe(screen.getByRole(tt.wantFocus.role, { name: tt.wantFocus.name }));
    });
  }
});

describe("useTemplateDelete の消せなかったとき", () => {
  const isDefault = new Error("TEMPLATE_IS_DEFAULT", {
    cause: { code: "TEMPLATE_IS_DEFAULT", projectNames: ["線形代数", "微積分"] },
  });
  const cases: Array<{
    name: string;
    error: Error;
    wantCancelOnly: boolean;
    wantBanner: string | null;
    wantProjects: string[] | null;
    wantFocus: string;
  }> = [
    {
      name: "既定で断られたら閉じずに本文を替え、「やめる」だけにしてそこへ移る",
      error: isDefault,
      wantCancelOnly: true,
      wantBanner: null,
      wantProjects: ["線形代数", "微積分"],
      wantFocus: "やめる",
    },
    {
      name: "もう無ければ閉じずに Banner で示し、「やめる」だけにしてそこへ移る",
      error: appError("TEMPLATE_NOT_FOUND"),
      wantCancelOnly: true,
      wantBanner: "このテンプレートはもうありません。",
      wantProjects: null,
      wantFocus: "やめる",
    },
    {
      name: "消せなかったら閉じずに Banner で出し、もう一度押せるようにする",
      error: appError("SAVE_FAILED"),
      wantCancelOnly: false,
      wantBanner: "削除できませんでした。",
      wantProjects: null,
      wantFocus: "削除する",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answer("Delete", tt.error);
      const { deleting, deleted, openAndConfirm } = renderDelete([first, second]);

      await openAndConfirm(first, "解説");

      expect(deleting().cancelOnly).toBe(tt.wantCancelOnly);
      expect(deleting().banner?.title ?? null).toBe(tt.wantBanner);
      expect(deleting().blockedBy?.projectNames ?? null).toEqual(tt.wantProjects);
      expect(document.activeElement).toBe(screen.getByRole("button", { name: tt.wantFocus }));
      expect(deleted).toEqual([]);
      expect(shownToasts).toEqual([]);
    });
  }

  it("もう無かった後に閉じると、消せたときと同じく次に選ばれる行へ移って選び直す", async () => {
    answer("Delete", appError("TEMPLATE_NOT_FOUND"));
    const { hook, deleting, deleted, openAndConfirm } = renderDelete([first, second]);
    await openAndConfirm(first, "解説");

    act(() => {
      deleting().cancel();
    });

    expect(hook().deleting).toBeNull();
    expect(deleted).toEqual(["a"]);
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "行b" }));
  });

  // 画面が住所を書くところは、どれも種類を入れる。種類を持たない住所（PR #225 の前に積んだ戻るの履歴など）だけが、
  // 選んだテンプレートが無くなった後の読み直しで、見ていなかった種類を出しうる。そのときも、出した種類の行へ移る守りを確かめる
  it("種類を持たない住所でもう無かった後に閉じると、読み直しで pickTemplate が出した種類の、選び直した行へ移る", async () => {
    answer("Delete", appError("TEMPLATE_NOT_FOUND"));
    const derive2 = template({ id: "d", kind: "derive", name: "派生の問い", state: "saved" });
    const { deleting, deleted, openAndConfirm, showKind } = renderDelete([first, second, derive, derive2], "root");
    await openAndConfirm(first, "解説");
    // 読み直した一覧に a は無く、住所は { templateId: "a" } だけなので、種類の切り替えの先頭（派生用）に落ちる
    const { kind } = pickTemplate([second, derive, derive2], { templateId: first.id });
    expect(kind).toBe("derive");
    showKind(kind);

    act(() => {
      deleting().cancel();
    });

    expect(deleted).toEqual(["a"]);
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "行c" }));
  });

  it("既定で断られた後に閉じても選び直さない", async () => {
    answer("Delete", isDefault);
    const { hook, deleting, deleted, openAndConfirm } = renderDelete([first, second]);
    await openAndConfirm(first, "解説");

    act(() => {
      deleting().cancel();
    });

    expect(hook().deleting).toBeNull();
    expect(deleted).toEqual([]);
  });
});

describe("useTemplateDelete のやめる", () => {
  it("消さずに閉じ、次に開いたときは前の誤りを出さない", async () => {
    answer("Delete", appError("SAVE_FAILED"));
    const { hook, deleting, deleted, openAndConfirm } = renderDelete([first, second]);
    await openAndConfirm(first, "解説");

    act(() => {
      deleting().cancel();
    });
    expect(hook().deleting).toBeNull();

    act(() => {
      hook().openDelete(second, "短い解説");
    });
    expect(deleting().banner).toBeNull();
    expect(deleting().name).toBe("短い解説");
    expect(deleted).toEqual([]);
  });
});
