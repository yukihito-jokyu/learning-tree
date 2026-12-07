import { useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  CollapseAllBranchesRequest,
  CollapseBranchRequest,
  ExpandBranchRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { CollapsedBranchService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { videoKeys } from "./video";

// 枝を閉じる・開く・すべて閉じる（設計書の「表示の記録を保存する」の op=collapse・expand・collapse_all）。
// 閉じた枝はマップの動画の一覧（op=map の collapsed）で読むので、結果がどうであれ一覧を読み直す（断られたときも今の記録に合わせる）
export function useCollapsedBranchMutation() {
  const queryClient = useQueryClient();
  const onSettled = async () => {
    await queryClient.invalidateQueries({ queryKey: videoKeys.lists() });
  };
  const collapse = useMutation({
    mutationFn: (request: CollapseBranchRequest) => CollapsedBranchService.Collapse(request),
    onSettled,
  });
  const expand = useMutation({
    mutationFn: (request: ExpandBranchRequest) => CollapsedBranchService.Expand(request),
    onSettled,
  });
  const collapseAll = useMutation({
    mutationFn: (request: CollapseAllBranchesRequest) => CollapsedBranchService.CollapseAll(request),
    onSettled,
  });
  return {
    collapse: collapse.mutateAsync,
    expand: expand.mutateAsync,
    collapseAll: collapseAll.mutateAsync,
  };
}
