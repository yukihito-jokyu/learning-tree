import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectBandMap } from "./project-band-map";

// 画面の画像がまだ無いマップ（帯の始まりと切り出し点に題と用語を出す）
const noImages = () => null;

// 帯の「…」の項目（書き出す・付け替える）のテスト。project-band-map.test.tsx が lint の行の上限を超えるので分けた

afterEach(cleanup);

// 枝の開き閉じを確かめないテストで渡す、何もしない手当て
function branchHandlers() {
  return {
    onToggleBranch: vi.fn<(video: VideoResponse) => void>(),
    onCollapseAll: vi.fn<() => void>(),
    branchError: null,
  };
}

const twoMinutesMs = 120_000;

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

const menuHandler = () => vi.fn<(video: VideoResponse) => void>();

// 「…」の項目の手当て。呼ばれたかを見ないテストで使う
function menuHandlers() {
  return {
    onRename: menuHandler(),
    onReparent: menuHandler(),
    onExport: menuHandler(),
    onFix: menuHandler(),
    onDelete: menuHandler(),
  };
}

describe("ProjectBandMap の「…」", () => {
  it("作成中の動画の「…」には「MP4・PowerPointを書き出す」と「手直しする」を出さない（できるのは完了の動画だけ）", async () => {
    const user = userEvent.setup();
    render(
      <ProjectBandMap
        imageOf={noImages}
        videos={[{ ...root, state: "making", durationMs: 0 }]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        {...branchHandlers()}
        {...menuHandlers()}
      />,
    );
    await user.click(screen.getByRole("button", { name: "Go の io を学ぶのメニュー" }));
    expect(screen.getAllByRole("menuitem").map((item) => item.textContent)).toEqual(["名前を変える", "削除する"]);
  });
});

describe("ProjectBandMap の付け替え", () => {
  it("「別の動画に付け替える」は完了の派生の「…」にだけ出し、選ぶとその派生で onReparent を呼ぶ", async () => {
    const derived: VideoResponse = {
      ...root,
      id: "d",
      parentVideoId: root.id,
      cutTimeMs: twoMinutesMs,
      term: "Reader",
      title: "Reader とは",
      durationMs: twoMinutesMs,
    };
    const making: VideoResponse = { ...derived, id: "m", title: "作っている派生", state: "making", durationMs: 0 };
    const onReparent = vi.fn<(video: VideoResponse) => void>();
    const user = userEvent.setup();
    render(
      <ProjectBandMap
        imageOf={noImages}
        videos={[root, derived, making]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        onRename={vi.fn<(video: VideoResponse) => void>()}
        onReparent={onReparent}
        onExport={vi.fn<(video: VideoResponse) => void>()}
        onFix={vi.fn<(video: VideoResponse) => void>()}
        onDelete={vi.fn<(video: VideoResponse) => void>()}
        {...branchHandlers()}
      />,
    );
    const item = { name: "別の動画に付け替える" };
    await user.click(screen.getByRole("button", { name: "Go の io を学ぶのメニュー" }));
    expect(screen.queryByRole("menuitem", item)).toBeNull();
    await user.keyboard("{Escape}");
    await user.click(screen.getByRole("button", { name: "作っている派生のメニュー" }));
    expect(screen.queryByRole("menuitem", item)).toBeNull();
    await user.keyboard("{Escape}");
    await user.click(screen.getByRole("button", { name: "Reader とはのメニュー" }));
    await user.click(screen.getByRole("menuitem", item));
    expect(onReparent).toHaveBeenCalledWith(derived);
  });
});
