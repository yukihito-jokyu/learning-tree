import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { UpdateAppSettingRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { AppSettingService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const appSettingKeys = {
  all: ["app_setting"] as const,
  list: () => [...appSettingKeys.all, "list"] as const,
};

export function appSettingListQueryOptions() {
  return queryOptions({
    queryKey: appSettingKeys.list(),
    queryFn: async () => {
      const res = await AppSettingService.List();
      return res?.items ?? [];
    },
  });
}

export function useUpdateAppSettingMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateAppSettingRequest) => AppSettingService.Update(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: appSettingKeys.all });
    },
  });
}
