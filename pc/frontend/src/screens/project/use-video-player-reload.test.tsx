import { act, cleanup, render, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fakeVideoFrame } from "./video-fakes";
import type { PlayTarget } from "./use-video-player";
import { useVideoPlayer } from "./use-video-player";

const videoA = "0f8fad5b-d9cb-469f-a165-70867728950e";
const videoB = "7c9e6679-7425-40de-944b-e07fc1f90ae7";
const startMs = 12_500;
const laterMs = 30_000;
const helloWaitMs = 1000;
const halfWaitMs = 500;
const durationMs = 180_000;
const fixedDurationMs = 150_000;
// 開いたときの内容の版と、手直しで上がった版
const firstRevision = 1;
const fixedRevision = 2;

// マップの動画。版は手直しで上がる
function listed(id: string, contentRevision: number, duration = durationMs): PlayTarget {
  return { id, durationMs: duration, contentRevision, embedUrl: null };
}

type Player = { current: ReturnType<typeof useVideoPlayer> };

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  document.body.replaceChildren();
});

// 新しい枠を渡して読み込み終えたことにする
function attach(result: Player) {
  const fake = fakeVideoFrame();
  act(() => {
    result.current.frameRef(fake.frame);
    result.current.onLoad();
  });
  return fake;
}

// 動画を開き、中のつなぎの台本が名乗って再生の部品がそろい、laterMs まで進んだことにする
function openPlaying(result: Player) {
  act(() => {
    result.current.play(listed(videoA, firstRevision), startMs);
  });
  const fake = attach(result);
  act(() => {
    fake.receive({ type: "motion:hello" });
    fake.receive({ type: "motion:ready" });
    fake.receive({ type: "motion:position", ms: laterMs, playing: true });
  });
  return fake;
}

function renderPlayer(onPosition?: (videoId: string, durationMs: number, ms: number, playing: boolean) => void) {
  return renderHook(({ videos }: { videos: PlayTarget[] }) => useVideoPlayer({ videos, onPosition }), {
    initialProps: { videos: [listed(videoA, firstRevision), listed(videoB, firstRevision)] },
  });
}

describe("useVideoPlayer の中身が変わったときの読み直し", () => {
  const tests = [
    {
      name: "開いている動画の内容の版が上がったら、今の位置から読み込み直す",
      videos: [listed(videoA, fixedRevision), listed(videoB, firstRevision)],
      wantReload: true,
    },
    {
      name: "ほかの動画の版が上がっても読み込み直さない",
      videos: [listed(videoA, firstRevision), listed(videoB, fixedRevision)],
      wantReload: false,
    },
    {
      name: "開いている動画の版が同じなら、一覧を読み直しても読み込み直さない",
      videos: [listed(videoA, firstRevision), listed(videoB, firstRevision)],
      wantReload: false,
    },
  ];

  for (const tt of tests) {
    it(tt.name, () => {
      const { result, rerender } = renderPlayer();
      openPlaying(result);
      const firstKey = result.current.frameKey;

      rerender({ videos: tt.videos });

      expect(result.current.frameKey === firstKey).toBe(!tt.wantReload);
      expect(result.current.videoId).toBe(videoA);
      expect(result.current.status).toBe(tt.wantReload ? "loading" : "ready");
      expect(result.current.positionMs).toBe(laterMs);
    });
  }

  it("読み込み直した枠の台本が名乗ったら、読み込み直す前の位置から再生を頼む", () => {
    const { result, rerender } = renderPlayer();
    openPlaying(result);

    rerender({ videos: [listed(videoA, fixedRevision)] });
    const fake = attach(result);
    act(() => {
      fake.receive({ type: "motion:hello" });
      fake.receive({ type: "motion:ready" });
    });

    expect(fake.sent).toEqual([{ type: "motion:start", startMs: laterMs }]);
    expect(result.current.status).toBe("ready");
  });

  it("読み込めなかった動画も、版が上がれば読み込み直す", () => {
    const { result, rerender } = renderPlayer();
    act(() => {
      result.current.play(listed(videoA, firstRevision), 0);
    });
    attach(result);
    act(() => {
      vi.advanceTimersByTime(helloWaitMs);
    });
    expect(result.current.status).toBe("failed");

    rerender({ videos: [listed(videoA, fixedRevision)] });

    expect(result.current.status).toBe("loading");
  });

  it("前の枠の待ちの時間は、読み込み直した後に効かない", () => {
    const { result, rerender } = renderPlayer();
    act(() => {
      result.current.play(listed(videoA, firstRevision), 0);
    });
    attach(result);
    act(() => {
      vi.advanceTimersByTime(halfWaitMs);
    });

    rerender({ videos: [listed(videoA, fixedRevision)] });
    act(() => {
      vi.advanceTimersByTime(halfWaitMs);
    });

    expect(result.current.status).toBe("loading");
  });

  it("手直しで長さが今の位置より短くなったら、新しい長さの終わりから読み込み直す", () => {
    const shortDurationMs = laterMs - halfWaitMs;
    const { result, rerender } = renderPlayer();
    openPlaying(result);

    rerender({ videos: [listed(videoA, fixedRevision, shortDurationMs)] });
    expect(result.current.positionMs).toBe(shortDurationMs);
    const fake = attach(result);
    act(() => {
      fake.receive({ type: "motion:hello" });
    });

    expect(fake.sent).toEqual([{ type: "motion:start", startMs: shortDurationMs }]);
  });

  it("読み込み直した後は、手直しで変わった長さで位置を知らせる", () => {
    const positions: unknown[] = [];
    const { result, rerender } = renderPlayer((...args) => {
      positions.push(args);
    });
    openPlaying(result);

    rerender({ videos: [listed(videoA, fixedRevision, fixedDurationMs)] });
    const fake = attach(result);
    act(() => {
      fake.receive({ type: "motion:position", ms: laterMs, playing: true });
    });

    expect(positions.at(-1)).toEqual([videoA, fixedDurationMs, laterMs, true]);
  });

  it("読み込み直す前に、前の枠で見た範囲を送らせる", () => {
    let leaves = 0;
    const onLeave = () => {
      leaves += 1;
    };
    const current: { value: Player["current"] | undefined } = { value: undefined };
    // 部品と同じく、frameKey で枠を作り直して frameRef を付ける
    function Harness({ videos }: { videos: PlayTarget[] }) {
      const player = useVideoPlayer({ videos, onLeave });
      current.value = player;
      return player.src === undefined ? null : (
        <iframe key={player.frameKey} ref={player.frameRef} title="動画" sandbox="allow-scripts" />
      );
    }
    const view = render(<Harness videos={[listed(videoA, firstRevision)]} />);
    act(() => {
      current.value?.play(listed(videoA, firstRevision), 0);
    });
    // 初めに開いたときの知らせは数えない
    leaves = 0;

    view.rerender(<Harness videos={[listed(videoA, fixedRevision)]} />);

    expect(leaves).toBe(1);
  });
});
