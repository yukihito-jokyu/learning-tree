import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { PublishPublicationRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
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
