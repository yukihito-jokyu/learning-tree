import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  PublishPublicationRequest,
  UnpublishPublicationRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { PublicationService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const publicationKeys = {
  all: ["publication"] as const,
  list: () => [...publicationKeys.all, "list"] as const,
};

export function publicationListQueryOptions() {
  return queryOptions({
    queryKey: publicationKeys.list(),
    queryFn: async () => (await PublicationService.List()) ?? [],
  });
}

export function usePublishPublicationMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (request: PublishPublicationRequest) => {
      const res = await PublicationService.Publish(request);
      if (res === null) {
        throw new Error("公開の処理を始めた答えが空でした");
      }
      return res;
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: publicationKeys.all });
    },
  });
}

// 公開をやめる。公開の状態が変わるので、公開の一覧を読み直す
export function useUnpublishPublicationMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (request: UnpublishPublicationRequest) => {
      const res = await PublicationService.Unpublish(request);
      if (res === null) {
        throw new Error("公開をやめる処理を始めた答えが空でした");
      }
      return res;
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: publicationKeys.all });
    },
  });
}
