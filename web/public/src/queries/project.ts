import { queryOptions } from "@tanstack/react-query";
import { requestPub } from "../pub-client";
import { projectListSchema } from "../schemas/project";

export const projectKeys = {
  all: ["project"] as const,
  list: () => [...projectKeys.all, "list"] as const,
};

// 開くたびに読む（設計書の公開ページの「更新通知」）
export function projectListQueryOptions() {
  return queryOptions({
    queryKey: projectKeys.list(),
    queryFn: () => requestPub("projects", projectListSchema),
  });
}
