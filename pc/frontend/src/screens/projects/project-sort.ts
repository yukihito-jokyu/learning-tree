import type { ProjectResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 並び順（ui.md の「最近開いた順・名前順・作った順」）
export const projectSorts = [
  { value: "opened", label: "最近開いた順" },
  { value: "name", label: "名前順" },
  { value: "created", label: "作った順" },
] as const;

export type ProjectSort = (typeof projectSorts)[number]["value"];

// 選ぶ欄の値が並び順の1つかを確かめる。option の value は文字列で返るので、型に戻すときに使う
export function isProjectSort(value: string): value is ProjectSort {
  return projectSorts.some((sort) => sort.value === value);
}

const nameCollator = new Intl.Collator("ja");

// 並び順ごとの比べ方。同じなら id で決め、並びが揺れないようにする
const compares: Record<ProjectSort, (a: ProjectResponse, b: ProjectResponse) => number> = {
  // 最近開いたものが上
  opened: (a, b) => b.openedAt - a.openedAt,
  name: (a, b) => nameCollator.compare(a.name, b.name),
  // 作った順に、古いものが上
  created: (a, b) => a.createdAt - b.createdAt,
};

// filterAndSort は、名前の部分一致で絞り（前後の空白を除き、大文字と小文字を区別しない）、並び順で並べる
export function filterAndSort(
  projects: readonly ProjectResponse[],
  query: string,
  sort: ProjectSort,
): ProjectResponse[] {
  const needle = query.trim().toLowerCase();
  return projects
    .filter((project) => project.name.toLowerCase().includes(needle))
    .toSorted((a, b) => compares[sort](a, b) || a.id.localeCompare(b.id));
}
