import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { CreateProjectRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const projectKeys = {
  all: ["project"] as const,
  list: () => [...projectKeys.all, "list"] as const,
};

export function projectListQueryOptions() {
  return queryOptions({
    queryKey: projectKeys.list(),
    queryFn: async () => {
      const res = await ProjectService.List();
      return res?.items ?? [];
    },
  });
}

export function useCreateProjectMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CreateProjectRequest) => ProjectService.Create(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: projectKeys.all });
    },
  });
}

// 開いた時刻を残すので、一覧の最近開いた順が変わる。成功したら一覧を読み直す
export function useOpenProjectMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (projectId: string) => ProjectService.Open({ projectId }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: projectKeys.all });
    },
  });
}
