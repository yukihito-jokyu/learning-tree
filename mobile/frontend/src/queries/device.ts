import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { PairDeviceRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { DeviceService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";

export const deviceKeys = {
  all: ["device"] as const,
  detail: () => [...deviceKeys.all, "detail"] as const,
};

export function deviceQueryOptions() {
  return queryOptions({ queryKey: deviceKeys.detail(), queryFn: () => DeviceService.Get() });
}

export function usePairDeviceMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: PairDeviceRequest) => DeviceService.Pair(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: deviceKeys.all });
    },
  });
}
