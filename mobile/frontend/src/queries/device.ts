import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  NotifyResponse,
  PairDeviceRequest,
  UpdateNotifyRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { DeviceService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { clearDeviceRejected } from "../device-rejected";

export const deviceKeys = {
  all: ["device"] as const,
  detail: () => [...deviceKeys.all, "detail"] as const,
  notify: () => [...deviceKeys.all, "notify"] as const,
};

export function deviceQueryOptions() {
  return queryOptions({ queryKey: deviceKeys.detail(), queryFn: () => DeviceService.Get() });
}

// つなげたら、断られた理由の帯を消す（#318）
export function usePairDeviceMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: PairDeviceRequest) => DeviceService.Pair(request),
    onSuccess: async () => {
      clearDeviceRejected();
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

// 設定の「お知らせ」の区画のスイッチの値と知らせの状態（#293）。中核の知らせ notify_changed で読み直す（notifications.ts）
export function notifyQueryOptions() {
  return queryOptions({ queryKey: deviceKeys.notify(), queryFn: () => DeviceService.GetNotify() });
}

// スイッチ「できたら知らせる」を切り替える。中核は送れなくても誤りにせず、準備中の状態を返すので、答えをそのまま置く。
// 鍵を断られたときも、中核は鍵を消して誤りにしないので、つないでいるかを読み直す（#318）
export function useUpdateNotifyMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateNotifyRequest) => DeviceService.UpdateNotify(request),
    onSuccess: async (notify: NotifyResponse | null) => {
      queryClient.setQueryData(deviceKeys.notify(), notify);
      await queryClient.invalidateQueries({ queryKey: deviceKeys.detail() });
    },
    // 中核は値を置いた後に誤りを返すことがあるので、断られたら保管の値を読み直す
    onError: () => queryClient.invalidateQueries({ queryKey: deviceKeys.notify() }),
  });
}
