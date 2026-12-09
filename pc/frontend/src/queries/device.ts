import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  RenameDeviceRequest,
  UnpairDeviceRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { DeviceService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// つないだスマホ（設計書の devices）。中核が新しくスマホを加えたら device_paired の知らせで取り直す（notifications.ts）
export const deviceKeys = {
  all: ["device"] as const,
  list: () => [...deviceKeys.all, "list"] as const,
};

export function deviceListQueryOptions() {
  return queryOptions({
    queryKey: deviceKeys.list(),
    queryFn: async () => {
      const res = await DeviceService.List();
      if (res === null) {
        throw new Error("つないだスマホの一覧が空でした");
      }
      return res;
    },
  });
}

export function useRenameDeviceMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (request: RenameDeviceRequest) => {
      const res = await DeviceService.Rename(request);
      if (res === null) {
        throw new Error("名前を変えた答えが空でした");
      }
      return res;
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: deviceKeys.all });
    },
  });
}

// 外す。already（既に外してあった）でも一覧から消えるよう、成功したら取り直す
export function useUnpairDeviceMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (request: UnpairDeviceRequest) => {
      const res = await DeviceService.Unpair(request);
      if (res === null) {
        throw new Error("外した答えが空でした");
      }
      return res;
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: deviceKeys.all });
    },
  });
}
