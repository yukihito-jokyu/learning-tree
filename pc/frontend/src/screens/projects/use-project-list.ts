import { useState } from "react";
import type { RefObject } from "react";
import { flushSync } from "react-dom";
import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 「…」のメニューから開いているモーダル。project は開いたときの内容
export type OpenDialog =
  { kind: "edit"; project: ProjectResponse } | { kind: "delete"; project: ProjectResponse } | null;

export type ProjectListOptions = {
  projects: readonly ProjectResponse[];
  // 削除できた後に、フォーカスを移す先。一覧が残れば検索の欄、空になれば「プロジェクトを作る」
  searchRef: RefObject<HTMLInputElement | null>;
  createButtonRef: RefObject<HTMLButtonElement | null>;
};

// プロジェクトの一覧の判断。「…」のメニューから開くモーダルと、削除できた後のフォーカスの行き先を持つ。
// モーダルを閉じると「…」のボタンへフォーカスが戻る。削除できたときはそのボタンがカードごと無くなるので、
// 先に確かめを閉じて（開いている間は、ほかの場所にフォーカスを移せない）、検索の欄（一覧が空になるなら「プロジェクトを作る」）へ移す
export function useProjectList({ projects, searchRef, createButtonRef }: ProjectListOptions) {
  const [dialog, setDialog] = useState<OpenDialog>(null);

  const close = () => {
    setDialog(null);
  };

  const deleted = (project: ProjectResponse) => {
    flushSync(close);
    const empty = projects.every((item) => item.id === project.id);
    (empty ? createButtonRef.current : searchRef.current)?.focus();
  };

  return {
    dialog,
    openEdit: (project: ProjectResponse) => {
      setDialog({ kind: "edit", project });
    },
    openDelete: (project: ProjectResponse) => {
      setDialog({ kind: "delete", project });
    },
    close,
    deleted,
  };
}
