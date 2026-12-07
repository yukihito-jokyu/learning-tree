import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  CreateProjectRequest,
  DeleteProjectRequest,
  UpdateProjectRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const projectKeys = {
  all: ["project"] as const,
  list: () => [...projectKeys.all, "list"] as const,
  deletePreview: (projectId: string) => [...projectKeys.all, "delete-preview", projectId] as const,
};

export function projectListQueryOptions() {
  return queryOptions({
    queryKey: projectKeys.list(),
    queryFn: async () => {
      const res = await ProjectService.List();
      return res?.items ?? [];
    },
  });
}

// 削除すると一緒に消える本数（設計書の「プロジェクトを削除する」の confirm=false）。確かめを開くたびに数え直す
export function projectDeletePreviewQueryOptions(projectId: string) {
  return queryOptions({
    queryKey: projectKeys.deletePreview(projectId),
    queryFn: async () => {
      const res = await ProjectService.PreviewDelete({ projectId });
      if (res === null) {
        throw new Error("本数の答えが空だった");
      }
      return res;
    },
    staleTime: 0,
    gcTime: 0,
  });
}

export function useCreateProjectMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CreateProjectRequest) => ProjectService.Create(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: projectKeys.all });
    },
  });
}

// 直した結果がどうであれ一覧を読み直す（ui.md の「保存の答えで一覧を読み直す」）。REVISION_CONFLICT のときも新しい内容と版を読む
export function useUpdateProjectMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateProjectRequest) => ProjectService.Update(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: projectKeys.all });
    },
  });
}

// 消した結果がどうであれ一覧を読み直す（もう無かったときも一覧から消す）。
// 消したプロジェクトの本数を数え直さないよう、読み直すのは一覧だけにする
export function useDeleteProjectMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: DeleteProjectRequest) => ProjectService.Delete(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: projectKeys.list() });
    },
  });
}

// PC の画面でプロジェクトを開いたことを記録する（設計書の「表示の記録を保存する」の op=open）。opened_at は PC の画面が
// プロジェクトを開いてマップを読むときだけ更新し、知らせで読み直すときは更新しない（人が決めた（2026-12-07、PR #197））。
// そのため、プロジェクトの画面へ移るときに経路の loader から1回だけ呼ぶ（loader から呼ぶことは pc rules 10.2・10.3 の例外として
// 人が決めた（2026-12-07、PR #197））。
// 記録できなくてもプロジェクトの画面は開き、マップの読み込みが誤りを示すので、ここでは失敗を捨てる。
// 一覧はプロジェクトの一覧の画面に戻ったときに読み直すので、ここでは読み直さない
export async function recordProjectOpened(projectId: string): Promise<void> {
  try {
    await ProjectService.Open({ projectId });
  } catch {
    // 上のとおり捨てる
  }
}
