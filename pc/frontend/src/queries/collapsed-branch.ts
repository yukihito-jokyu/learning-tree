import { useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  CollapseAllBranchesRequest,
  CollapseBranchRequest,
  ExpandBranchRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { CollapsedBranchService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { videoKeys } from "./video";

// 枝を閉じる・開く・すべて閉じる（設計書の「表示の記録を保存する」の op=collapse・expand・collapse_all）。
// 閉じた枝はマップの動画の一覧（op=map の collapsed）で読むので、どれも結果がどうであれ一覧を読み直す（断られたときも今の記録に合わせる）

// 枝を閉じる（op=collapse）
export function useCollapseCollapsedBranchMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CollapseBranchRequest) => CollapsedBranchService.Collapse(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: videoKeys.lists() });
    },
  });
}

// 閉じた枝を開く（op=expand）
export function useExpandCollapsedBranchMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: ExpandBranchRequest) => CollapsedBranchService.Expand(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: videoKeys.lists() });
    },
  });
}

// 元の動画から出る枝をすべて閉じる（op=collapse_all）
export function useCollapseAllCollapsedBranchMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CollapseAllBranchesRequest) => CollapsedBranchService.CollapseAll(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: videoKeys.lists() });
    },
  });
}
