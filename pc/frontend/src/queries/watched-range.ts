import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { UpdateWatchedRangeRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { WatchedRangeService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { videoKeys } from "./video";

// 再生した範囲を保存する（設計書の「表示の記録を保存する」の op=watched）。再生した範囲はマップの動画の一覧（op=map の watched）で
// 読むので、保存できたら動画の一覧を読み直す
export function useUpdateWatchedRangeMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateWatchedRangeRequest) => WatchedRangeService.Update(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: videoKeys.all });
    },
  });
}
