import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  AddVoiceRequest,
  CheckRecordingRequest,
  SaveVoiceRequest,
  TryVoiceRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { VoiceService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const voiceKeys = {
  all: ["voice"] as const,
  page: () => [...voiceKeys.all, "page"] as const,
};

export function voicePageQueryOptions() {
  return queryOptions({
    queryKey: voiceKeys.page(),
    queryFn: async () => {
      const res = await VoiceService.Page();
      if (res === null) {
        throw new Error("声の画面の値が空でした");
      }
      return res;
    },
  });
}

export function useSaveVoiceMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: SaveVoiceRequest) => VoiceService.Save(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: voiceKeys.all });
    },
  });
}

// 試しに読む。状態を変えないので、読み直さない
export function useTryVoiceMutation() {
  return useMutation({
    mutationFn: async (request: TryVoiceRequest) => {
      const res = await VoiceService.Try(request);
      if (res === null) {
        throw new Error("試しに読んだ答えが空でした");
      }
      return res;
    },
  });
}

// 録音を確かめる。状態を変えないので、読み直さない
export function useCheckRecordingMutation() {
  return useMutation({
    mutationFn: async (request: CheckRecordingRequest) => {
      const res = await VoiceService.CheckRecording(request);
      if (res === null) {
        throw new Error("録音を確かめた答えが空でした");
      }
      return res;
    },
  });
}

// 声を登録する。成功でも失敗でも、終わったら声の一覧を読み直す（設計書の「設定 › 声」の更新通知）。voice add が声を作り終えてから
// 失敗したときは、声が local-tts に残って一覧に入るので、名前が使えなくなったことを画面の一覧と名前の欄に出す（人が決めた、
// 2026-12-07、PR #182）
export function useAddVoiceMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (request: AddVoiceRequest) => {
      const res = await VoiceService.Add(request);
      if (res === null) {
        throw new Error("声を登録した答えが空でした");
      }
      return res;
    },
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: voiceKeys.all });
    },
  });
}
