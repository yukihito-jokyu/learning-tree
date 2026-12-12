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

// このスマホを外す。端末の鍵を消すので、PC から読んだもの（一覧・キュー・つなぎ込み）を全て空にして読み直させる
// （ほかのタブに外す前の中身を残さない。作業役の案（人の確認待ち、#261））。外せなかったときも、鍵がもう無い
// （DEVICE_NOT_PAIRED）ことがあるので、つないでいるかを読み直す
export function useUnpairDeviceMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => DeviceService.Unpair(),
    onSuccess: async () => {
      await queryClient.resetQueries();
    },
    onError: async () => {
      await queryClient.invalidateQueries({ queryKey: deviceKeys.all });
    },
  });
}
