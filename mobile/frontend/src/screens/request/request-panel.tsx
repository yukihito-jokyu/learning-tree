import { useQuery } from "@tanstack/react-query";
import type {
  ProjectResponse,
  VideoListResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/mobile/internal/adapter/wails";
import { templateListQueryOptions } from "../../queries/template";
import { videoListQueryOptions } from "../../queries/video";
import { RequestForm } from "./request-form";
import type { RequestSearch } from "./request-search";
import { cuttable } from "./request-time";

type RequestPanelProps = {
  search: RequestSearch;
  // PC のプロジェクトの一覧（1つ以上）
  projects: readonly ProjectResponse[];
  onSearchChange: (search: RequestSearch) => void;
};

// 住所の動画が切り出せるなら、その動画
function parentOf(videos: VideoListResponse | null | undefined, videoId: string | undefined) {
  const video = videos?.items?.find((v) => v.id === videoId);
  return video !== undefined && cuttable(video) ? video : undefined;
}

// 住所の検索の値から、種類・プロジェクト・派生の動画を決め、その種類のテンプレートと派生の動画を読んでフォームに渡す。
// 住所のプロジェクトが一覧に無ければ先頭、派生の動画が切り出せなければ選んでいないことにする
export function RequestPanel({ search, projects, onSearchChange }: RequestPanelProps) {
  const kind = search.kind ?? "root";
  const project = projects.find((p) => p.id === search.projectId) ?? projects.at(0);
  const templates = useQuery(templateListQueryOptions(kind));
  const wantsParent = kind === "derive" && search.videoId !== undefined;
  const videos = useQuery({ ...videoListQueryOptions(project?.id ?? ""), enabled: wantsParent });
  const parent = wantsParent ? parentOf(videos.data, search.videoId) : undefined;
  if (project === undefined) {
    return null;
  }
  return (
    <RequestForm
      kind={kind}
      projects={projects}
      project={project}
      parent={parent}
      parentLoading={wantsParent && videos.isPending}
      templates={templates}
      onKindChange={(next) => {
        onSearchChange({ ...search, kind: next === "derive" ? "derive" : undefined });
      }}
      onProjectChange={(projectId) => {
        // プロジェクトを変えたら、派生の動画は選び直す
        onSearchChange({ kind: search.kind, projectId });
      }}
    />
  );
}
