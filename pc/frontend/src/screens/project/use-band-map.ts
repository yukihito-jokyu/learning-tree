import { useMemo } from "react";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";

// 帯のマップの1段。video の帯を、マップの左端から offsetMs の所に lengthMs の長さで描く。depth は階層（0 が元の動画）。
// cuts はこの帯から切り出した派生と、帯の中の切り出し点（atMs）で、切り出し点の早い順
export type BandRow = {
  video: VideoResponse;
  depth: number;
  offsetMs: number;
  lengthMs: number;
  cuts: BandCut[];
};

// 帯の上の切り出し点。atMs は親の帯の長さで止めた切り出し点（手直しで親が短くなった派生も、親の帯の右端に置く）。
// branchCount はこの切り出し点から出る枝の先の帯の本数（派生と、そこから先の派生）で、枝を閉じると隠れる本数
export type BandCut = { video: VideoResponse; atMs: number; branchCount: number };

// 長さが分からない動画（作成中）の帯の既定の長さ（設計書の F011 の「既定の幅の点線で出す」）
export const makingLengthMs = 60_000;

function lengthOf(video: VideoResponse): number {
  return video.state === "ready" && video.durationMs > 0 ? video.durationMs : makingLengthMs;
}

// 帯のマップの並べ方（設計書の「帯のマップを示し、枝を折りたたむ」の2・4）。元の動画を作った順に置き、それぞれから深さ優先でたどって
// 派生を親の下に並べる。派生の帯は、親の帯の切り出し点の真下から始める。同じ親の派生は切り出し点の遅い順に並べ、
// 枝の線が下の帯と重ならないようにする（デザインの BandMapD と同じ）。親が一覧に無い派生は、元の動画と同じに上の段から置く。
// 閉じた枝（collapsed の派生）は、その派生とそこから先の派生を並べない。切り出し点は親の帯に残す
export function layoutBands(videos: readonly VideoResponse[]): BandRow[] {
  const ids = new Set(videos.map((video) => video.id));
  const childrenOf = new Map<string, VideoResponse[]>();
  for (const video of videos) {
    if (video.parentVideoId !== null && ids.has(video.parentVideoId)) {
      childrenOf.set(video.parentVideoId, [...(childrenOf.get(video.parentVideoId) ?? []), video]);
    }
  }
  const sizes = new Map<string, number>();
  // 派生とそこから先の派生の本数。元の動画からたどれる派生だけを数えるので、親子は輪にならない
  const sizeOf = (video: VideoResponse): number => {
    const known = sizes.get(video.id);
    if (known !== undefined) {
      return known;
    }
    const size = 1 + (childrenOf.get(video.id) ?? []).reduce((sum, child) => sum + sizeOf(child), 0);
    sizes.set(video.id, size);
    return size;
  };
  const rows: BandRow[] = [];
  const placed = new Set<string>();
  const place = (video: VideoResponse, depth: number, offsetMs: number) => {
    if (placed.has(video.id)) {
      return;
    }
    placed.add(video.id);
    const lengthMs = lengthOf(video);
    // 切り出し点が親の長さを超える派生（手直しで親が短くなり、切り出し点を確かめてほしいもの）は、親の帯の右端に止める
    const cuts = (childrenOf.get(video.id) ?? []).map((child) => ({
      video: child,
      atMs: Math.min(child.cutTimeMs ?? 0, lengthMs),
      branchCount: sizeOf(child),
    }));
    rows.push({ video, depth, offsetMs, lengthMs, cuts: cuts.toSorted((a, b) => a.atMs - b.atMs) });
    for (const cut of cuts.toSorted((a, b) => b.atMs - a.atMs)) {
      if (!cut.video.collapsed) {
        place(cut.video, depth + 1, offsetMs + cut.atMs);
      }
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
