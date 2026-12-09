import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { YouTubePlayer } from "@learning-tree/ui/player/youtube-player";

afterEach(cleanup);

describe("YouTubePlayer", () => {
  it.each([
    {
      name: "動画の ID の埋め込みの住所を開く",
      videoId: "dQw4w9WgXcQ",
      wantSrc: "https://www.youtube.com/embed/dQw4w9WgXcQ",
    },
    { name: "ID に住所の区切りがあれば包む", videoId: "a/b?c", wantSrc: "https://www.youtube.com/embed/a%2Fb%3Fc" },
  ])("$name", ({ videoId, wantSrc }) => {
    render(<YouTubePlayer videoId={videoId} title="第1回 fmt" />);
    const frame = screen.getByTitle("第1回 fmt");
    expect(frame.getAttribute("src")).toBe(wantSrc);
    // YouTube は送り元の Referer を求める
    expect(frame.getAttribute("referrerpolicy")).toBe("strict-origin-when-cross-origin");
    expect(frame.getAttribute("allow")).toContain("encrypted-media");
    expect(frame.hasAttribute("allowfullscreen")).toBe(true);
    // 画面全体の移動（allow-top-navigation）は許さない
    expect(frame.getAttribute("sandbox")).toBe("allow-scripts allow-same-origin allow-presentation allow-popups");
  });

  it.each([
    {
      name: "始める時刻を秒に切り捨てて start に入れ、押して選んだので自動で再生する",
      startMs: 134_900,
      want: "?start=134&autoplay=1",
    },
    { name: "0ミリ秒からでも自動で再生する", startMs: 0, want: "?start=0&autoplay=1" },
  ])("$name", ({ startMs, want }) => {
    render(<YouTubePlayer videoId="dQw4w9WgXcQ" title="第1回 fmt" startMs={startMs} />);
    expect(screen.getByTitle("第1回 fmt").getAttribute("src")).toBe(`https://www.youtube.com/embed/dQw4w9WgXcQ${want}`);
  });
});
