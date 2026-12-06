import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";
import type {
  CreateTemplateRequest,
  DeleteTemplateRequest,
  DuplicateTemplateRequest,
  TemplateResponse,
  UpdateDraftTemplateRequest,
  UpdateTemplateRequest,
  UpdateTemplateResponse,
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

// 保存が通ったら、読み直しを待たずに、送った中身と答えの版・状態を一覧に写す。読み直しが失敗しても、
// 欄が保存する前の中身と古い版に戻らないようにするため。名前・説明・長さは中核と同じく前後の空白を除く
// （domain/template の検査）。答えに日時は無いので、保存した日時はこの画面の今で置き、読み直しで中核の値に替わる
function applySaved(queryClient: QueryClient, request: UpdateTemplateRequest, res: UpdateTemplateResponse | null) {
  if (res === null) {
    return;
  }
  queryClient.setQueryData<TemplateResponse[]>(templateKeys.list(), (prev) =>
    prev?.map((t) =>
      t.id === res.templateId
        ? {
            ...t,
            name: request.name.trim(),
            description: (request.description ?? "").trim(),
            lengthLabel: (request.lengthLabel ?? "").trim(),
            body: request.body,
            state: res.state,
            revision: res.revision,
            updatedAt: Date.now(),
          }
        : t,
    ),
  );
}

// 保存の結果がどうであれ一覧を読み直す（ui.md の「保存の答えで一覧を読み直す」）
export function useUpdateTemplateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateTemplateRequest) => TemplateService.Update(request),
    onSuccess: (res, request) => {
      applySaved(queryClient, request, res);
    },
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: templateKeys.all });
    },
  });
}

export function useUpdateDraftTemplateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateDraftTemplateRequest) => TemplateService.UpdateDraft(request),
    onSuccess: (res, request) => {
      applySaved(queryClient, request, res);
    },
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

// 消せたら、読み直しを待たずに一覧から外す。消したテンプレートを選んだままにせず、すぐに別のテンプレートを選ぶため。
// 結果がどうであれ一覧を読み直す（ui.md の「保存の答えで一覧を読み直す」）
export function useDeleteTemplateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: DeleteTemplateRequest) => TemplateService.Delete(request),
    onSuccess: (_res, request) => {
      queryClient.setQueryData<TemplateResponse[]>(templateKeys.list(), (prev) =>
        prev?.filter((t) => t.id !== request.templateId),
      );
    },
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: templateKeys.all });
    },
  });
}
