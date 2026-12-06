import { useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { Skeleton } from "@learning-tree/ui/components/skeleton";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { errorMessage } from "../../error-messages";
import { projectListQueryOptions } from "../../queries/project";
import { ProjectList } from "./project-list";
import { ProjectsHeader } from "./projects-header";

// プロジェクトの画面。見出しの行に題・名前の検索・「プロジェクトを作る」を並べ（デザインの ProjectList.dc.html）、
// 下に作ったプロジェクトのカードを出す。1つを選ぶとそのプロジェクトの画面を開く
export function ProjectsScreen() {
  const { data, error, isPending, refetch } = useQuery(projectListQueryOptions());
  const [query, setQuery] = useState("");
  const createLinkRef = useRef<HTMLAnchorElement>(null);
  const searchRef = useRef<HTMLInputElement>(null);

  const body = () => {
    if (isPending) {
      return (
        <div className="flex flex-col gap-5">
          <Skeleton className="h-13 w-80" />
          <div className="grid grid-cols-2 gap-6">
            <Skeleton className="h-28 rounded-xl" />
            <Skeleton className="h-28 rounded-xl" />
          </div>
        </div>
      );
    }
    if (error !== null) {
      const text = errorMessage(error);
      return (
        <ErrorState
          icon={<CircleAlertIcon className="size-8" />}
          title={text.title}
          description={text.description}
          onRetry={() => {
            void refetch();
          }}
        />
      );
    }
    return <ProjectList projects={data} query={query} searchRef={searchRef} createLinkRef={createLinkRef} />;
  };

  return (
    <div className="flex max-w-300 flex-col gap-5 p-8">
      <ProjectsHeader
        searchable={data !== undefined && data.length > 0}
        query={query}
        onQueryChange={setQuery}
        searchRef={searchRef}
        createLinkRef={createLinkRef}
      />
      {body()}
    </div>
  );
}
