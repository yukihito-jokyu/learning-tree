import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectBandMap } from "./project-band-map";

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
const derived: VideoResponse = { ...root, id: "c", parentVideoId: "r", cutTimeMs: 60_000, term: "EOF", title: "EOF" };

const handler = () => vi.fn<(video: VideoResponse) => void>();

describe("ProjectBandMap の選んでいる切り出し点", () => {
  it.each([
    { name: "再生の枠で派生を開いていれば、その切り出し元を選んでいる", playingId: "c", want: "true" },
    { name: "切り出し元の動画を開いていれば、切り出し点は選んでいない", playingId: "r", want: null },
    { name: "何も開いていなければ、切り出し点は選んでいない", playingId: undefined, want: null },
  ])("$name", ({ playingId, want }) => {
    render(
      <ProjectBandMap
        imageOf={() => null}
        videos={[root, derived]}
        playingId={playingId}
        positionMs={0}
        watchedOf={() => []}
        onToggleBranch={handler()}
        onCollapseAll={vi.fn<() => void>()}
        branchError={null}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        onRename={handler()}
        onReparent={handler()}
        onExport={handler()}
        onFix={handler()}
        onDelete={handler()}
      />,
    );
    const cut = screen.getByRole("button", { name: "「Go の io を学ぶ」を「EOF」の 1:00 から再生する" });
    expect(cut.getAttribute("aria-current")).toBe(want);
  });
});
