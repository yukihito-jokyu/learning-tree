import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectBandMap } from "./project-band-map";

// 画面の画像がまだ無いマップ（帯の始まりと切り出し点に題と用語を出す）
const noImages = () => null;
// 題を帯の上の行で探すときに、画像の場所に出した題（読み上げない）を外す
const outsideImages = "script, style, [data-slot='band-map-image'] p";

afterEach(cleanup);

const root: VideoResponse = {
  id: "r",
  parentVideoId: null,
  cutTimeMs: null,
  term: null,
  title: "Go の io を学ぶ",
  state: "ready",
  durationMs: 600_000,
  needsCutCheck: false,
  watched: [],
  failed: false,
  revision: 0,
  collapsed: false,
  startImage: null,
  cutImage: null,
  contentRevision: 1,
  embedUrl: null,
};

type BranchHandlers = Pick<Parameters<typeof ProjectBandMap>[0], "onToggleBranch" | "onCollapseAll" | "branchError">;

function branchHandlers(): BranchHandlers {
  return {
    onToggleBranch: vi.fn<(video: VideoResponse) => void>(),
    onCollapseAll: vi.fn<() => void>(),
    branchError: null,
  };
}

// 元の動画 r から「EOF」の派生 c、c から「Close」の派生 g を切り出したマップ
function branchVideos(collapsed: boolean): VideoResponse[] {
  return [
    root,
    { ...root, id: "c", parentVideoId: "r", cutTimeMs: 420_000, term: "EOF", title: "EOFはエラーなのか", collapsed },
    { ...root, id: "g", parentVideoId: "c", cutTimeMs: 60_000, term: "Close", title: "Closeを忘れたら" },
  ];
}

function renderBranches(videos: VideoResponse[], handlers = branchHandlers()) {
  render(
    <ProjectBandMap
      imageOf={noImages}
      videos={videos}
      playingId={undefined}
      positionMs={0}
      watchedOf={() => []}
      onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
      onRename={vi.fn<(video: VideoResponse) => void>()}
      onReparent={vi.fn<(video: VideoResponse) => void>()}
      onExport={vi.fn<(video: VideoResponse) => void>()}
      onFix={vi.fn<(video: VideoResponse) => void>()}
      onDelete={vi.fn<(video: VideoResponse) => void>()}
      {...handlers}
    />,
  );
  return handlers;
}

describe("ProjectBandMap の枝の開き閉じ", () => {
  it("開いている枝は先の帯を出し、印を押すとその派生で onToggleBranch を呼ぶ", async () => {
    const user = userEvent.setup();
    const handlers = renderBranches(branchVideos(false));
    expect(screen.getByText("派生 2本 · 表示中 2本 · 帯の太さは階層、青は見終わった部分")).toBeDefined();
    expect(screen.getByText("Closeを忘れたら", { ignore: outsideImages })).toBeDefined();
    await user.click(screen.getByRole("button", { name: "「EOF」（7:00）の枝を閉じる" }));
    expect(handlers.onToggleBranch).toHaveBeenCalledWith(expect.objectContaining({ id: "c" }));
  });

  it("閉じた枝は先の帯を隠し、隠れている本数を印と名前と上の行に出す。切り出し点は親の帯に残す", () => {
    renderBranches(branchVideos(true));
    expect(screen.getByText("派生 2本 · 表示中 0本 · 帯の太さは階層、青は見終わった部分")).toBeDefined();
    expect(screen.queryByText("EOFはエラーなのか")).toBeNull();
    expect(screen.queryByText("Closeを忘れたら", { ignore: outsideImages })).toBeNull();
    expect(screen.getByRole("button", { name: "「EOF」（7:00）の枝を開く（隠れている派生 2本）" }).textContent).toBe(
      "+2",
    );
    expect(screen.getByRole("button", { name: "「Go の io を学ぶ」を「EOF」の 7:00 から再生する" })).toBeDefined();
  });

  it("「すべて閉じる」を押すと onCollapseAll を呼ぶ。派生が無ければ出さない", async () => {
    const user = userEvent.setup();
    const handlers = renderBranches(branchVideos(false));
    await user.click(screen.getByRole("button", { name: "すべて閉じる" }));
    expect(handlers.onCollapseAll).toHaveBeenCalledOnce();
    cleanup();
    renderBranches([root]);
    expect(screen.queryByRole("button", { name: "すべて閉じる" })).toBeNull();
  });

  it("開き閉じを保存できなかったときは、上の行の下に要点と次にすることを分けた Banner を出す", () => {
    renderBranches(branchVideos(false), {
      ...branchHandlers(),
      branchError: { title: "保存できませんでした。", description: "もう一度お試しください。" },
    });
    const alert = screen.getByRole("alert");
    expect(within(alert).getByText("保存できませんでした。").dataset.slot).toBe("alert-title");
    expect(within(alert).getByText("もう一度お試しください。").dataset.slot).toBe("alert-description");
  });
});
