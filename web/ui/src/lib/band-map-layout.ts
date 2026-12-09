// 帯のマップの並べ方（設計書の「帯のマップを示し、枝を折りたたむ」の2・4）の、見るだけの画面（公開ページ）の向けの純粋な関数。
// PC の画面の layoutBands（pc/frontend の use-band-map.ts）と同じ並べ方で、枝の開き閉じと作成中の帯を持たない
// （公開の情報には完了した動画だけが載る）。データは使う側が渡し、ここは並べるだけにする

// 並べる動画1本。parentId は切り出した元の動画（元の動画は null）、cutTimeMs は親の中の切り出し点
export type BandLayoutVideo = { id: string; parentId: string | null; cutTimeMs: number | null; durationMs: number };

// 帯の上の切り出し点。atMs は親の帯の長さで止めた切り出し点
export type BandLayoutCut<T extends BandLayoutVideo> = { video: T; atMs: number };

// 帯のマップの1段。video の帯を、マップの左端から offsetMs の所に lengthMs の長さで描く。depth は階層（0 が元の動画）。
// cuts はこの帯から切り出した派生と帯の中の切り出し点で、切り出し点の早い順
export type BandLayoutRow<T extends BandLayoutVideo> = {
  video: T;
  depth: number;
  offsetMs: number;
  lengthMs: number;
  cuts: Array<BandLayoutCut<T>>;
};

function byCutTime<T extends BandLayoutVideo>(a: T, b: T): number {
  return (a.cutTimeMs ?? 0) - (b.cutTimeMs ?? 0);
}

// parentId から切り出した派生を、切り出し点の早い順に返す（設計書の公開ページの「切り出し点の時刻の順」）
export function derivedVideos<T extends BandLayoutVideo>(videos: readonly T[], parentId: string): T[] {
  return videos.filter((video) => video.parentId === parentId).toSorted(byCutTime);
}

// 元の動画を一覧の順に置き、それぞれから深さ優先でたどって派生を親の下に並べる。派生の帯は、親の帯の切り出し点の真下から始める。
// 同じ親の派生は切り出し点の遅い順に並べ、枝の線が下の帯と重ならないようにする（デザインの BandMapD と同じ）。
// 親が一覧に無い派生は、元の動画と同じに上の段から置く
export function layoutBandRows<T extends BandLayoutVideo>(videos: readonly T[]): Array<BandLayoutRow<T>> {
  const ids = new Set(videos.map((video) => video.id));
  const rows: Array<BandLayoutRow<T>> = [];
  const placed = new Set<string>();
  const place = (video: T, depth: number, offsetMs: number) => {
    if (placed.has(video.id)) {
      return;
    }
    placed.add(video.id);
    const lengthMs = video.durationMs;
    // 切り出し点が親の長さを超える派生（手直しで親が短くなったもの）は、親の帯の右端に止める
    const cuts = derivedVideos(videos, video.id).map((child) => ({
      video: child,
      atMs: Math.min(child.cutTimeMs ?? 0, lengthMs),
    }));
    rows.push({ video, depth, offsetMs, lengthMs, cuts });
    for (const cut of cuts.toReversed()) {
      place(cut.video, depth + 1, offsetMs + cut.atMs);
    }
  };
  for (const video of videos) {
    if (video.parentId === null || !ids.has(video.parentId)) {
      place(video, 0, 0);
    }
  }
  return rows;
}
