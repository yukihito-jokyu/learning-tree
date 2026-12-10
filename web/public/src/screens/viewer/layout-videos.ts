import type { BandLayoutVideo } from "@learning-tree/ui/lib/band-map-layout";
import type { MapVideo } from "../../schemas/map";

// 帯のマップの並べ方（@learning-tree/ui の band-map-layout）に渡す形。video は答えの1本をそのまま持つ
export type LayoutVideo = BandLayoutVideo & { video: MapVideo };

export function layoutVideos(videos: readonly MapVideo[]): LayoutVideo[] {
  return videos.map((video) => ({
    id: video.id,
    parentId: video.parent_video_id,
    cutTimeMs: video.cut_time_ms,
    durationMs: video.duration_ms,
    video,
  }));
}
