import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectBandMap } from "./project-band-map";
import type { WatchedSpan } from "./use-watched-range";

afterEach(cleanup);

const tenMinutesMs = 600_000;
const twoMinutesMs = 120_000;

const root: VideoResponse = {
  id: "r",
  parentVideoId: null,
  cutTimeMs: null,
  term: null,
  title: "Go の io を学ぶ",
  state: "ready",
  durationMs: tenMinutesMs,
  needsCutCheck: false,
  watched: [],
  failed: false,
  revision: 0,
};

describe("ProjectBandMap", () => {
  it.each([
    { name: "再生していなければ 0:00", watched: [], want: "再生 0:00 / 10:00" },
    {
      name: "再生した範囲を足した長さを出す",
      watched: [{ startMs: 0, endMs: twoMinutesMs }],
      want: "再生 2:00 / 10:00",
    },
  ])("$name を帯の上の行と帯のボタンの名前に出す", ({ watched, want }: { watched: WatchedSpan[]; want: string }) => {
    render(
      <ProjectBandMap
        videos={[root]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => watched}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        onRename={vi.fn<(video: VideoResponse) => void>()}
      />,
    );
    expect(screen.getByText(want)).toBeDefined();
    expect(screen.getByRole("button", { name: `「Go の io を学ぶ」を再生する（${want}）` })).toBeDefined();
  });

  it("切り出し点が親の長さを超える派生は、位置は親の右端に止め、時刻の文と名前は記録の切り出し点にする", () => {
    const onPlay = vi.fn<(video: VideoResponse, startMs: number) => void>();
    const beyond: VideoResponse = {
      ...root,
      id: "c",
      parentVideoId: "r",
      cutTimeMs: 660_000,
      term: "Close",
      title: "Closeを忘れたら",
      needsCutCheck: true,
    };
    render(
      <ProjectBandMap
        videos={[root, beyond]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        onPlay={onPlay}
        onRename={vi.fn<(video: VideoResponse) => void>()}
      />,
    );
    const cut = screen.getByRole("button", { name: "「Go の io を学ぶ」を「Close」の 11:00 から再生する" });
    expect(screen.getByText("11:00")).toBeDefined();
    expect(screen.getByText("「Close」11:00 から")).toBeDefined();
    cut.click();
    expect(onPlay).toHaveBeenCalledWith(root, tenMinutesMs);
  });

  it("帯の上の行の「…」から「名前を変える」を選ぶと、その動画で onRename を呼ぶ", async () => {
    const onRename = vi.fn<(video: VideoResponse) => void>();
    const user = userEvent.setup();
    render(
      <ProjectBandMap
        videos={[root]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        onRename={onRename}
      />,
    );
    const trigger = screen.getByRole("button", { name: "Go の io を学ぶのメニュー" });
    await user.click(trigger);
    await user.click(screen.getByRole("menuitem", { name: "名前を変える" }));
    expect(onRename).toHaveBeenCalledWith(root);
    // 項目を選ぶと「…」へ戻る（開いたモーダルを閉じたときに戻る先）
    expect(document.activeElement).toBe(trigger);
  });

  it("帯で Shift+F10 を押すとその動画のメニューを開き、「名前を変える」を選ぶと帯へ戻る", async () => {
    const onRename = vi.fn<(video: VideoResponse) => void>();
    const user = userEvent.setup();
    render(
      <ProjectBandMap
        videos={[root]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        onRename={onRename}
      />,
    );
    const band = screen.getAllByRole("button").at(0);
    band?.focus();
    await user.keyboard("{Shift>}{F10}{/Shift}");
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "名前を変える" }));
    await user.keyboard("{Enter}");
    expect(onRename).toHaveBeenCalledWith(root);
    // 開いたモーダルを閉じたときは、押した帯へ戻る
    expect(document.activeElement).toBe(band);
  });
});
