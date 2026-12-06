import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type {
  CreateTemplateRequest,
  DuplicateTemplateRequest,
  UpdateDraftTemplateRequest,
  UpdateTemplateRequest,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { TemplateService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

export const templateKeys = {
  all: ["template"] as const,
  list: () => [...templateKeys.all, "list"] as const,
};

export function templateListQueryOptions() {
  return queryOptions({
    queryKey: templateKeys.list(),
    queryFn: async () => {
      const res = await TemplateService.List();
      return res?.items ?? [];
    },
  });
}

export function useCreateTemplateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: CreateTemplateRequest) => TemplateService.Create(request),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: templateKeys.all });
    },
  });
}

// 保存の結果がどうであれ一覧を読み直す（ui.md の「保存の答えで一覧を読み直す」）
export function useUpdateTemplateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateTemplateRequest) => TemplateService.Update(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: templateKeys.all });
    },
  });
}

export function useUpdateDraftTemplateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateDraftTemplateRequest) => TemplateService.UpdateDraft(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: templateKeys.all });
    },
  });
}

// 写しの下書きは一覧に出るので、答えの後に一覧を読み直す（ui.md の「保存の答えで一覧を読み直す」）
export function useDuplicateTemplateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: DuplicateTemplateRequest) => TemplateService.Duplicate(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: templateKeys.all });
    },
  });
}
