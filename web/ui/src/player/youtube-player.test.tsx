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
});
