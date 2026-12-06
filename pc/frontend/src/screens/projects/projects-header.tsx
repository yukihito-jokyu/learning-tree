import type { RefObject } from "react";
import { Button } from "@learning-tree/ui/components/button";
import { SearchField } from "@learning-tree/ui/components/search-field";
import { PlusIcon } from "@learning-tree/ui/icons/plus";

type ProjectsHeaderProps = {
  // 検索の欄を出すか。さがすプロジェクトがあるときだけ出す
  searchable: boolean;
  query: string;
  onQueryChange: (query: string) => void;
  // 「プロジェクトを作る」で呼ぶ。作るモーダルを開く
  onCreate: () => void;
  searchRef: RefObject<HTMLInputElement | null>;
  createButtonRef: RefObject<HTMLButtonElement | null>;
};

// 見出しの行。題を左に、名前の検索と「プロジェクトを作る」を右に並べる（デザインの ProjectList.dc.html）
export function ProjectsHeader({
  searchable,
  query,
  onQueryChange,
  onCreate,
  searchRef,
  createButtonRef,
}: ProjectsHeaderProps) {
  return (
    <div className="flex flex-wrap items-center gap-4">
      <h1 className="mr-auto text-title">プロジェクト</h1>
      {searchable ? (
        <SearchField
          ref={searchRef}
          label="プロジェクトを名前でさがす"
          placeholder="プロジェクトを名前でさがす"
          value={query}
          onChange={(event) => {
            onQueryChange(event.target.value);
          }}
          className="w-80 max-w-full"
        />
      ) : null}
      <Button ref={createButtonRef} onClick={onCreate}>
        <PlusIcon className="size-5" />
        プロジェクトを作る
      </Button>
    </div>
  );
}
