import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { SaveClientYouTubeAccountRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { YouTubeAccountService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const youTubeAccountKeys = {
  all: ["youtube-account"] as const,
  detail: () => [...youTubeAccountKeys.all, "detail"] as const,
};

export function youTubeAccountQueryOptions() {
  return queryOptions({
    queryKey: youTubeAccountKeys.detail(),
    queryFn: async () => {
      const res = await YouTubeAccountService.Get();
      if (res === null) {
        throw new Error("YouTube のアカウントの状態が空でした");
      }
      return res;
    },
  });
}

export function useSaveClientYouTubeAccountMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: SaveClientYouTubeAccountRequest) => YouTubeAccountService.SaveClient(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: youTubeAccountKeys.all });
    },
  });
}

// つなぐ。ブラウザーで許可を待つ間は答えが返らないので、signal を止めると中核への呼び出しを取り消す（中核は YOUTUBE_CANCELED で終える）
export function useConnectYouTubeAccountMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (signal: AbortSignal) => {
      const call = YouTubeAccountService.Connect();
      // 呼び出しを始める前に止められていたら（TanStack Query は mutationFn を少し後で呼ぶ）、すぐ取り消す
      if (signal.aborted) {
        void call.cancel();
      }
      signal.addEventListener("abort", () => {
        void call.cancel();
      });
      const res = await call;
      if (res === null) {
        throw new Error("つないだ答えが空でした");
      }
      return res;
    },
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: youTubeAccountKeys.all });
    },
  });
}

export function useDisconnectYouTubeAccountMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      const res = await YouTubeAccountService.Disconnect();
      if (res === null) {
        throw new Error("外した答えが空でした");
      }
      return res;
    },
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: youTubeAccountKeys.all });
    },
  });
}
