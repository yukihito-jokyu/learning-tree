import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { fakeVideoFrame } from "./video-fakes";
import { useVideoPlayer } from "./use-video-player";

const videoA = "0f8fad5b-d9cb-469f-a165-70867728950e";
const videoB = "7c9e6679-7425-40de-944b-e07fc1f90ae7";
const startMs = 12_500;
const laterMs = 30_000;
const durationMs = 180_000;

afterEach(() => {
  cleanup();
  document.body.replaceChildren();
});

// 動画を開き、中のつなぎの台本が名乗って再生の部品がそろったことにする
function openReady(result: { current: ReturnType<typeof useVideoPlayer> }, videoId: string, at: number) {
  const fake = fakeVideoFrame();
  act(() => {
    result.current.play({ id: videoId, durationMs }, at);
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

describe("useVideoPlayer の読み直し", () => {
  const tests = [
    { name: "開いている動画なら、今の位置から読み込み直す", reloadId: videoA, wantReload: true },
    { name: "ほかの動画なら何もしない", reloadId: videoB, wantReload: false },
  ];

  for (const tt of tests) {
    it(tt.name, () => {
      const { result } = renderHook(() => useVideoPlayer({}));
      const fake = openReady(result, videoA, startMs);
      act(() => {
        fake.receive({ type: "motion:position", ms: laterMs, playing: true });
      });
      const firstKey = result.current.frameKey;

      act(() => {
        result.current.reload(tt.reloadId);
      });

      expect(result.current.frameKey === firstKey).toBe(!tt.wantReload);
      expect(result.current.videoId).toBe(videoA);
      expect(result.current.status).toBe(tt.wantReload ? "loading" : "ready");
      expect(result.current.positionMs).toBe(laterMs);
    });
  }

  it("何も開いていなければ何もしない", () => {
    const { result } = renderHook(() => useVideoPlayer({}));

    act(() => {
      result.current.reload(videoA);
    });

    expect(result.current.status).toBe("idle");
  });
});
