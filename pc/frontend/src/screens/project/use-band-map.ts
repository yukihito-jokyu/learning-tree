import { useMemo } from "react";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 帯のマップの1段。video の帯を、マップの左端から offsetMs の所に lengthMs の長さで描く。depth は階層（0 が元の動画）。
// cuts はこの帯から切り出した派生で、切り出し点の早い順
export type BandRow = {
  video: VideoResponse;
  depth: number;
  offsetMs: number;
  lengthMs: number;
  cuts: VideoResponse[];
};

// 長さが分からない動画（作成中）の帯の既定の長さ（設計書の F011 の「既定の幅の点線で出す」）
export const makingLengthMs = 60_000;

function lengthOf(video: VideoResponse): number {
  return video.state === "ready" && video.durationMs > 0 ? video.durationMs : makingLengthMs;
}

// 帯のマップの並べ方（設計書の「帯のマップを示し、枝を折りたたむ」の2）。元の動画を作った順に置き、それぞれから深さ優先でたどって
// 派生を親の下に並べる。派生の帯は、親の帯の切り出し点の真下から始める。同じ親の派生は切り出し点の遅い順に並べ、
// 枝の線が下の帯と重ならないようにする（デザインの BandMapD と同じ）。親が一覧に無い派生は、元の動画と同じに上の段から置く
export function layoutBands(videos: readonly VideoResponse[]): BandRow[] {
  const ids = new Set(videos.map((video) => video.id));
  const childrenOf = new Map<string, VideoResponse[]>();
  for (const video of videos) {
    if (video.parentVideoId !== null && ids.has(video.parentVideoId)) {
      childrenOf.set(video.parentVideoId, [...(childrenOf.get(video.parentVideoId) ?? []), video]);
    }
  }
  const rows: BandRow[] = [];
  const placed = new Set<string>();
  const place = (video: VideoResponse, depth: number, offsetMs: number) => {
    if (placed.has(video.id)) {
      return;
    }
    placed.add(video.id);
    const children = childrenOf.get(video.id) ?? [];
    rows.push({
      video,
      depth,
      offsetMs,
      lengthMs: lengthOf(video),
      cuts: children.toSorted((a, b) => (a.cutTimeMs ?? 0) - (b.cutTimeMs ?? 0)),
    });
    for (const child of children.toSorted((a, b) => (b.cutTimeMs ?? 0) - (a.cutTimeMs ?? 0))) {
      place(child, depth + 1, offsetMs + (child.cutTimeMs ?? 0));
    }
  };
  for (const video of videos) {
    if (video.parentVideoId === null || !ids.has(video.parentVideoId)) {
      place(video, 0, 0);
    }
  }
  return rows;
}

// 帯のマップの段。並べ方は動画の一覧が替わったときだけ計算し直す
export function useBandMap(videos: readonly VideoResponse[]): BandRow[] {
  return useMemo(() => layoutBands(videos), [videos]);
}
