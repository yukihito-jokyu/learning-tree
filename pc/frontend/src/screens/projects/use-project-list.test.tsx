import { act, cleanup, render, screen } from "@testing-library/react";
import { useRef } from "react";
import { afterEach, describe, expect, it } from "vitest";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { project } from "./project-fakes";
import { useProjectList } from "./use-project-list";

afterEach(cleanup);

type List = ReturnType<typeof useProjectList>;

// フックの今の答えを外へ出し、削除できた後のフォーカスの行き先（検索の欄と「プロジェクトを作る」）を置く
function renderList(projects: readonly ProjectResponse[]) {
  const latest: { current: List | null } = { current: null };
  function Harness() {
    const searchRef = useRef<HTMLInputElement>(null);
    const createButtonRef = useRef<HTMLButtonElement>(null);
    latest.current = useProjectList({ projects, searchRef, createButtonRef });
    return (
      <>
        <input aria-label="さがす" ref={searchRef} />
        <button type="button" ref={createButtonRef}>
          プロジェクトを作る
        </button>
        <button type="button">メニュー</button>
      </>
    );
  }
  render(<Harness />);
  const hook = () => {
    if (latest.current === null) {
      throw new Error("フックが動いていない");
    }
    return latest.current;
  };
  return { hook };
}

const go = project({ id: "p1", name: "Go" });
const algebra = project({ id: "p2", name: "線形代数" });

describe("useProjectList のモーダル", () => {
  it("直すと削除を、開いたときの内容で開き、閉じる", () => {
    const { hook } = renderList([go, algebra]);

    act(() => {
      hook().openEdit(go);
    });
    expect(hook().dialog).toEqual({ kind: "edit", project: go });

    act(() => {
      hook().openDelete(algebra);
    });
    expect(hook().dialog).toEqual({ kind: "delete", project: algebra });

    act(() => {
      hook().close();
    });
    expect(hook().dialog).toBeNull();
  });
});

describe("useProjectList の削除できた後", () => {
  const cases: Array<{ name: string; projects: ProjectResponse[]; deleted: ProjectResponse; wantFocus: string }> = [
    { name: "一覧が残るなら、確かめを閉じて検索の欄へ移る", projects: [go, algebra], deleted: go, wantFocus: "さがす" },
    {
      name: "最後の1つなら、確かめを閉じて「プロジェクトを作る」へ移る",
      projects: [go],
      deleted: go,
      wantFocus: "プロジェクトを作る",
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { hook } = renderList(tt.projects);
      act(() => {
        hook().openDelete(tt.deleted);
      });
      screen.getByRole("button", { name: "メニュー" }).focus();

      act(() => {
        hook().deleted(tt.deleted);
      });

      expect(hook().dialog).toBeNull();
      expect(document.activeElement).toBe(
        screen.queryByLabelText(tt.wantFocus) ?? screen.getByRole("button", { name: tt.wantFocus }),
      );
    });
  }
});
