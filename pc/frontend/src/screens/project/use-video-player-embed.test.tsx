import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { fakeVideoFrame } from "./video-fakes";
import type { PlayTarget } from "./use-video-player";
import { useVideoPlayer, videoSrc } from "./use-video-player";

const videoA = "0f8fad5b-d9cb-469f-a165-70867728950e";
const startMs = 12_500;
const laterMs = 30_000;
const durationMs = 180_000;
// 開いたときの内容の版と、手直しで上がった版
const firstRevision = 1;
const fixedRevision = 2;
// 中核が 127.0.0.1 で配る YouTube の埋め込みのページの住所
const embedUrl = "http://127.0.0.1:4321/embed/abc_DEF-123";

// マップの動画。embed は、YouTube に今の版が上がっていれば埋め込みのページの住所
function listed(contentRevision: number, embed: string | null): PlayTarget {
  return { id: videoA, durationMs, contentRevision, embedUrl: embed };
}

type Player = { current: ReturnType<typeof useVideoPlayer> };

afterEach(() => {
  cleanup();
  document.body.replaceChildren();
});

// 動画を選び、iframe を渡して読み込み終え、中の台本が名乗って再生の部品がそろったことにする
function openReady(result: Player, video: PlayTarget, at: number) {
  const fake = fakeVideoFrame();
  act(() => {
    result.current.play(video, at);
  });
  act(() => {
    result.current.frameRef(fake.frame);
    result.current.onLoad();
  });
  act(() => {
    fake.receive({ type: "motion:hello" });
    fake.receive({ type: "motion:ready" });
  });
  return fake;
}

describe("useVideoPlayer の YouTube の埋め込み", () => {
  const cases: Array<{
    name: string;
    embed: string | null;
    wantSrc: string;
    wantSandbox: string;
    wantEmbedded: boolean;
  }> = [
    {
      name: "YouTube に今の版が上がっていれば埋め込みのページを開き、sandbox は YouTube が要る許可だけを足す",
      embed: embedUrl,
      wantSrc: embedUrl,
      wantSandbox: "allow-scripts allow-same-origin allow-presentation allow-popups",
      wantEmbedded: true,
    },
    {
      name: "上がっていなければ動画の HTML を台本だけの sandbox で開く",
      embed: null,
      wantSrc: videoSrc(videoA),
      wantSandbox: "allow-scripts",
      wantEmbedded: false,
    },
  ];
  for (const tt of cases) {
    it(tt.name, () => {
      const { result } = renderHook(() => useVideoPlayer({}));

      const fake = openReady(result, listed(firstRevision, tt.embed), startMs);
      expect(result.current.src).toBe(tt.wantSrc);
      expect(result.current.embedded).toBe(tt.wantEmbedded);
      expect(result.current.sandbox).toBe(tt.wantSandbox);

      // 知らせのやりとりは HTML の動画と同じ
      act(() => {
        fake.receive({ type: "motion:position", ms: laterMs, playing: true });
      });
      act(() => {
        result.current.togglePlay();
      });
      expect(result.current.status).toBe("ready");
      expect(result.current.positionMs).toBe(laterMs);
      expect(fake.sent).toEqual([{ type: "motion:start", startMs }, { type: "motion:toggle" }]);
    });
  }

  it("選ぶ前は埋め込みではない", () => {
    const { result } = renderHook(() => useVideoPlayer({}));

    expect(result.current.embedded).toBe(false);
  });

  const reloadCases: Array<{
    name: string;
    opened: PlayTarget;
    listedNow: PlayTarget;
    wantReload: boolean;
    wantSrc: string;
  }> = [
    {
      name: "開いている動画を YouTube に上げ終えても、版が同じなら読み込み直さず動画の HTML のまま",
      opened: listed(firstRevision, null),
      listedNow: listed(firstRevision, embedUrl),
      wantReload: false,
      wantSrc: videoSrc(videoA),
    },
    {
      name: "版が上がって今の版が YouTube に上がっていれば、埋め込みのページで読み込み直す",
      opened: listed(firstRevision, null),
      listedNow: listed(fixedRevision, embedUrl),
      wantReload: true,
      wantSrc: embedUrl,
    },
    {
      name: "埋め込みで開いた動画の版が上がって YouTube の版が古くなれば、動画の HTML で読み込み直す",
      opened: listed(firstRevision, embedUrl),
      listedNow: listed(fixedRevision, null),
      wantReload: true,
      wantSrc: videoSrc(videoA),
    },
  ];
  for (const tt of reloadCases) {
    it(tt.name, () => {
      const { result, rerender } = renderHook(({ videos }: { videos: PlayTarget[] }) => useVideoPlayer({ videos }), {
        initialProps: { videos: [tt.opened] },
      });
      openReady(result, tt.opened, 0);
      const firstKey = result.current.frameKey;

      rerender({ videos: [tt.listedNow] });

      expect(result.current.frameKey === firstKey).toBe(!tt.wantReload);
      expect(result.current.src).toBe(tt.wantSrc);
    });
  }
});
