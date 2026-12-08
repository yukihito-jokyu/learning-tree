import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VideoResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { ProjectBandMap } from "./project-band-map";
import type { WatchedSpan } from "./use-watched-range";

// 画面の画像がまだ無いマップ（帯の始まりと切り出し点に題と用語を出す）
const noImages = () => null;

afterEach(cleanup);

// 枝の開き閉じを確かめないテストで渡す、何もしない手当て
function branchHandlers() {
  return {
    onToggleBranch: vi.fn<(video: VideoResponse) => void>(),
    onCollapseAll: vi.fn<() => void>(),
    branchError: null,
  };
}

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
  collapsed: false,
  startImage: null,
  cutImage: null,
};

const menuHandler = () => vi.fn<(video: VideoResponse) => void>();

// 「…」の項目の手当て。呼ばれたかを見ないテストで使う
function menuHandlers() {
  return { onRename: menuHandler(), onReparent: menuHandler(), onExport: menuHandler(), onDelete: menuHandler() };
}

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
        imageOf={noImages}
        videos={[root]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => watched}
        {...branchHandlers()}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        {...menuHandlers()}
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
        imageOf={noImages}
        videos={[root, beyond]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        {...branchHandlers()}
        onPlay={onPlay}
        {...menuHandlers()}
      />,
    );
    const cut = screen.getByRole("button", { name: "「Go の io を学ぶ」を「Close」の 11:00 から再生する" });
    expect(screen.getByText("11:00")).toBeDefined();
    expect(screen.getByText("「Close」11:00 から")).toBeDefined();
    cut.click();
    expect(onPlay).toHaveBeenCalledWith(root, tenMinutesMs);
  });

  it.each([
    { item: "名前を変える", want: "onRename" },
    { item: "MP4・PowerPointを書き出す", want: "onExport" },
    { item: "削除する", want: "onDelete" },
  ] as const)("帯の上の行の「…」から「$item」を選ぶと、その動画で $want を呼ぶ", async ({ item, want }) => {
    const handlers = {
      onRename: vi.fn<(video: VideoResponse) => void>(),
      onReparent: vi.fn<(video: VideoResponse) => void>(),
      onExport: vi.fn<(video: VideoResponse) => void>(),
      onDelete: vi.fn<(video: VideoResponse) => void>(),
    };
    const user = userEvent.setup();
    render(
      <ProjectBandMap
        imageOf={noImages}
        videos={[root]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        {...branchHandlers()}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        {...handlers}
      />,
    );
    const trigger = screen.getByRole("button", { name: "Go の io を学ぶのメニュー" });
    await user.click(trigger);
    await user.click(screen.getByRole("menuitem", { name: item }));
    expect(handlers[want]).toHaveBeenCalledWith(root);
    // 項目を選ぶと「…」へ戻る（開いたモーダルを閉じたときに戻る先）
    expect(document.activeElement).toBe(trigger);
  });

  it("帯で Shift+F10 を押すとその動画のメニューを開き、「名前を変える」を選ぶと帯へ戻る", async () => {
    const onRename = vi.fn<(video: VideoResponse) => void>();
    const user = userEvent.setup();
    render(
      <ProjectBandMap
        imageOf={noImages}
        videos={[root]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        {...branchHandlers()}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        onRename={onRename}
        onReparent={vi.fn<(video: VideoResponse) => void>()}
        onExport={vi.fn<(video: VideoResponse) => void>()}
        onDelete={vi.fn<(video: VideoResponse) => void>()}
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

describe("ProjectBandMap の帯の上の行", () => {
  it.each([
    {
      name: "作成の失敗",
      video: {
        ...root,
        id: "f",
        parentVideoId: "r",
        cutTimeMs: 540_000,
        term: "埋め込み",
        state: "making",
        durationMs: 0,
        failed: true,
      },
      kept: ["「埋め込み」9:00 から", "失敗"],
    },
    {
      name: "切り出し点の確かめと再生中",
      video: { ...root, id: "n", parentVideoId: "r", cutTimeMs: 540_000, term: "埋め込み", needsCutCheck: true },
      kept: ["「埋め込み」9:00 から", "切り出し点を確かめてください", "再生中"],
    },
  ])("行が狭くても題だけを省略の印で切って全文を title に出し、$name の札は縮ませない", ({ video, kept }) => {
    render(
      <ProjectBandMap
        imageOf={noImages}
        videos={[root, { ...video, title: "構造体の埋め込みとメソッドの昇格" }]}
        playingId={video.id}
        positionMs={0}
        watchedOf={() => []}
        {...branchHandlers()}
        onPlay={vi.fn<(item: VideoResponse, startMs: number) => void>()}
        {...menuHandlers()}
      />,
    );
    const title = screen.getByText("構造体の埋め込みとメソッドの昇格", {
      // 画像の場所に出した題（読み上げない）を外し、帯の上の行の題を探す
      ignore: "script, style, [data-slot='band-map-image'] p",
    });
    expect(title.getAttribute("title")).toBe("構造体の埋め込みとメソッドの昇格");
    expect(title.classList).toContain("truncate");
    expect(title.classList).toContain("min-w-0");
    for (const text of kept) {
      expect(screen.getByText(text).classList).toContain("shrink-0");
    }
  });
});

// Tooltip が出るまでの待ち
const showDelayMs = 500;

// 元の動画1本の帯のマップを描き、その「…」を返す
function renderMap() {
  render(
    <ProjectBandMap
      imageOf={noImages}
      videos={[root]}
      playingId={undefined}
      positionMs={0}
      watchedOf={() => []}
      {...branchHandlers()}
      onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
      {...menuHandlers()}
    />,
  );
  return screen.getByRole("button", { name: "Go の io を学ぶのメニュー" });
}

function wait() {
  act(() => {
    vi.advanceTimersByTime(showDelayMs);
  });
}

// 吹き出しは aria-hidden なので、role ではなく data-slot で探す
function bubble(): HTMLElement | null {
  return document.querySelector<HTMLElement>("[data-slot=tooltip-content]");
}

// userEvent は Testing Library の待ち（setTimeout）が偽の時計で進まず止まるので、操作は fireEvent と focus で起こす。
// jsdom の :focus-visible は :focus と同じに当たるので、focus をキーボードで移ったフォーカスとして扱う
describe("ProjectBandMap の「…」の Tooltip", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it.each([
    {
      name: "マウスを乗せる",
      start: (trigger: HTMLElement) => {
        fireEvent.pointerEnter(trigger, { pointerType: "mouse" });
      },
    },
    {
      name: "キーボードでフォーカスする",
      start: (trigger: HTMLElement) => {
        act(() => {
          trigger.focus();
        });
      },
    },
  ])("$name と、0.5秒後に「…」の名前と同じ文を出す", ({ start }) => {
    const trigger = renderMap();
    start(trigger);
    wait();
    expect(bubble()?.textContent).toBe(trigger.getAttribute("aria-label"));
  });

  it("一覧が開いている間は、乗せても出さない", () => {
    const trigger = renderMap();
    fireEvent.click(trigger);
    expect(trigger.getAttribute("aria-expanded")).toBe("true");
    fireEvent.pointerEnter(trigger, { pointerType: "mouse" });
    wait();
    expect(bubble()).toBeNull();
  });

  it("吹き出しは最上層に出し、「…」の下に左端をそろえて置く（帯の上の行の箱で切れない）", () => {
    // jsdom は配置を計算しないので、「…」を包む枠の位置だけを差し替える
    const menuBox = DOMRect.fromRect({ x: 300, y: 100, width: 44, height: 44 });
    vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function rect(this: HTMLElement) {
      return this.dataset.slot === "tooltip" ? menuBox : new DOMRect();
    });
    const trigger = renderMap();
    fireEvent.pointerEnter(trigger, { pointerType: "mouse" });
    wait();
    vi.restoreAllMocks();
    expect(bubble()?.classList).toContain("fixed");
    expect(bubble()?.style.getPropertyValue("left")).toBe("300px");
    expect(bubble()?.style.getPropertyValue("top")).toBe("144px");
  });
});

describe("ProjectBandMap の画面の画像", () => {
  it("帯の始まりに始まりの画像を、切り出し点に派生の切り出し点の画像を重ね、無い画像の場所には題と用語を出す", () => {
    const derived: VideoResponse = {
      ...root,
      id: "c",
      parentVideoId: "r",
      cutTimeMs: 134_000,
      term: "io.Reader",
      title: "io.Readerとは",
      durationMs: twoMinutesMs,
    };
    const images: Record<string, string> = {
      "r:start": "data:image/jpeg;base64,Ug==",
      "c:cut": "data:image/jpeg;base64,Qw==",
    };
    const { container } = render(
      <ProjectBandMap
        imageOf={(videoId, kind) => images[`${videoId}:${kind}`] ?? null}
        videos={[root, derived]}
        playingId={undefined}
        positionMs={0}
        watchedOf={() => []}
        {...branchHandlers()}
        onPlay={vi.fn<(video: VideoResponse, startMs: number) => void>()}
        {...menuHandlers()}
      />,
    );
    // 出す順は、元の動画の始まり・その切り出し点・派生の始まり
    const slots = [...container.querySelectorAll('[data-slot="band-map-image"]')].map(
      (slot) => slot.querySelector("img")?.getAttribute("src") ?? slot.textContent,
    );
    expect(slots).toEqual(["data:image/jpeg;base64,Ug==", "data:image/jpeg;base64,Qw==", "io.Readerとは"]);
  });
});
