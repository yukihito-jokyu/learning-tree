import { queryOptions, useMutation, useQueries, useQueryClient } from "@tanstack/react-query";
import type {
  DeleteVideoRequest,
  ExportVideoRequest,
  RenameVideoRequest,
  ReparentVideoRequest,
  RestoreVideoRequest,
  UpdateVideoRequest,
  VideoResponse,
} from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { VideoService } from "../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { requestKeys } from "./request";

// キーは中核の知らせ map_changed で取り直す ["video"] の下に置く（notifications.ts）
export const videoKeys = {
  all: ["video"] as const,
  lists: () => [...videoKeys.all, "list"] as const,
  list: (projectId: string) => [...videoKeys.lists(), projectId] as const,
  deletePreview: (videoId: string) => [...videoKeys.all, "delete-preview", videoId] as const,
  deletedLists: () => [...videoKeys.all, "deleted-list"] as const,
  deletedList: (projectId: string) => [...videoKeys.deletedLists(), projectId] as const,
  fixContent: (videoId: string) => [...videoKeys.all, "fix-content", videoId] as const,
};

// プロジェクトの削除していない動画を作った順に読む（設計書の「記録を読み取る」の op=map）
export function videoListQueryOptions(projectId: string) {
  return queryOptions({
    queryKey: videoKeys.list(projectId),
    queryFn: async () => {
      const res = await VideoService.List({ projectId });
      return res?.items ?? [];
    },
  });
}

// 画面の画像の種類（設計書の「記録を読み取る」の op=image の image_kind）
export type VideoImageKind = "start" | "cut";

// 画面の画像のキー。画像の名前は写る中身が変わると変わるので、名前をキーに入れ、名前が同じ間は読み直さない。
// 知らせ map_changed で取り直す ["video"] の外に置き、マップを読み直すたびに画像を読み直さない（人が決めた（2026-12-08、PR #221 の質問で答えた））
export const videoImageKeys = {
  image: (videoId: string, kind: VideoImageKind, name: string) => ["video-image", videoId, kind, name] as const,
};

// 動画の始まりか切り出し点の画面の画像を、img の src に入れる data: の住所にして読む（op=image）。
// 画像が無いと中核が答えたときは、読み直さずに画像の場所に題を出す（失敗の文は出さない）
export function videoImageQueryOptions(videoId: string, kind: VideoImageKind, name: string) {
  return queryOptions({
    queryKey: videoImageKeys.image(videoId, kind, name),
    queryFn: async () => {
      const res = await VideoService.GetImage({ videoId, kind });
      if (res === null) {
        throw new Error("画像の答えが空だった");
      }
      return `data:image/jpeg;base64,${res.jpeg}`;
    },
    staleTime: Number.POSITIVE_INFINITY,
    retry: false,
  });
}

// 一覧の動画が持っている画面の画像（op=map の startImage・cutImage が null でないもの）を読み、動画と種類から画像の住所を引く関数を
// 返す。まだ読めていない・読めなかった・持っていない画像は null で、画面は画像の場所に題を出す
export function useVideoImages(videos: VideoResponse[]): (videoId: string, kind: VideoImageKind) => string | null {
  const wanted = videos.flatMap((video) =>
    (
      [
        ["start", video.startImage],
        ["cut", video.cutImage],
      ] as const
    ).flatMap(([kind, name]) => (name === null ? [] : [{ videoId: video.id, kind, name }])),
  );
  const results = useQueries({
    queries: wanted.map(({ videoId, kind, name }) => videoImageQueryOptions(videoId, kind, name)),
  });
  const sources = new Map(
    wanted.map(({ videoId, kind }, index) => [`${videoId}:${kind}`, results[index]?.data ?? null]),
  );
  function imageOf(videoId: string, kind: VideoImageKind): string | null {
    return sources.get(`${videoId}:${kind}`) ?? null;
  }
  return imageOf;
}

// 動画の題を変える。結果がどうであれマップを読み直す（ui.md の「答えでマップを読み直す」。
// 版が違ったときと動画が消されていたときも、新しい版と一覧にする）
export function useRenameVideoMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: RenameVideoRequest) => VideoService.Rename(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: videoKeys.all });
    },
  });
}

// 削除すると一緒に消える派生の本数（設計書の「動画を削除する」の confirm=false）。確かめを開くたびに数え直す
export function videoDeletePreviewQueryOptions(videoId: string) {
  return queryOptions({
    queryKey: videoKeys.deletePreview(videoId),
    queryFn: async () => {
      const res = await VideoService.PreviewDelete({ videoId });
      if (res === null) {
        throw new Error("本数の答えが空だった");
      }
      return res;
    },
    staleTime: 0,
    gcTime: 0,
  });
}

// 動画を削除する。結果がどうであれマップを読み直す（ui.md の「答えでマップを読み直す」。もう削除されていたときも一覧から消す）。
// 消した動画の本数を数え直さないよう、読み直すのはマップと削除した動画の一覧だけにする
export function useDeleteVideoMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: DeleteVideoRequest) => VideoService.Delete(request),
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: videoKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: videoKeys.deletedLists() }),
      ]);
    },
  });
}

// プロジェクトの元に戻せる削除のまとまりを、削除した時刻の新しい順に読む（設計書の「記録を読み取る」の op=deleted_videos）
export function deletedVideoListQueryOptions(projectId: string) {
  return queryOptions({
    queryKey: videoKeys.deletedList(projectId),
    queryFn: async () => {
      const res = await VideoService.ListDeleted({ projectId });
      return res?.items ?? [];
    },
  });
}

// 元に戻す削除のまとまりと、知らせに出す題（削除した動画の題）
export type RestoreTarget = {
  deleteGroupId: string;
  title: string;
};

// 削除のまとまりを元に戻す（設計書の「削除した動画を元に戻す」）。結果がどうであれ、マップと削除した動画の一覧を読み直す
// （もう戻っていたときも、期限を過ぎていたときも、今の一覧にする）。
// onRestored・onFailed は useMutation の側で呼ぶ。mutate に渡す手当てと違い、呼んだ部品が外れた後でも呼ばれる
// （削除の知らせはプロジェクトの画面を離れても残り、そこから戻せるため）
export function useRestoreVideoMutation(handlers: {
  onRestored: (target: RestoreTarget) => void;
  onFailed: (error: Error) => void;
}) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (target: RestoreTarget) => {
      const request: RestoreVideoRequest = { deleteGroupId: target.deleteGroupId };
      return VideoService.Restore(request);
    },
    onSuccess: (_res, target) => {
      handlers.onRestored(target);
    },
    onError: (error) => {
      handlers.onFailed(error);
    },
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: videoKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: videoKeys.deletedLists() }),
      ]);
    },
  });
}

// 派生の切り出し元を付け替える。結果がどうであれマップを読み直す（題を変えるときと同じく、版が違ったときと動画が消されていたときも、
// 新しい版と一覧にする）
export function useReparentVideoMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: ReparentVideoRequest) => VideoService.Reparent(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: videoKeys.all });
    },
  });
}

// 完了の動画の書き出しを作成キューに入れる（設計書の「書き出しを頼む」）。動画は変わらないので、読み直すのは作成キューの一覧だけにする
export function useExportVideoMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: ExportVideoRequest) => VideoService.Export(request),
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: requestKeys.all });
    },
  });
}

// 完了の動画の場面ごとの文字とナレーションの文と内容の版（設計書の「記録を読み取る」の op=fix_content）。手直しを開くたびに読み直す
export function videoFixContentQueryOptions(videoId: string) {
  return queryOptions({
    queryKey: videoKeys.fixContent(videoId),
    queryFn: async () => {
      const res = await VideoService.ListFixContent({ videoId });
      if (res === null) {
        throw new Error("手直しの中身の答えが空だった");
      }
      return res;
    },
    staleTime: 0,
    gcTime: 0,
  });
}

// 画面で直した文を保存する（設計書の「手直しを保存する（画面で直す）」）。結果がどうであれ、マップと手直しの中身と作成キューを読み直す
// （内容の版が違ったときも新しい中身にする。ナレーションを直すと声の作り直しの依頼が作成キューに入る）
export function useUpdateVideoMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (request: UpdateVideoRequest) => VideoService.Update(request),
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: videoKeys.all }),
        queryClient.invalidateQueries({ queryKey: requestKeys.all }),
      ]);
    },
  });
}
