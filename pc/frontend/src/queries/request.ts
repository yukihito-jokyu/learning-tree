import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { CreateRequestRequest } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { RequestService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const requestKeys = {
  all: ["request"] as const,
};

export function useCreateRequestMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CreateRequestRequest) => RequestService.Create(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}
