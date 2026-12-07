import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Menu, MenuItem } from "@learning-tree/ui/components/menu";
import { Tooltip } from "@learning-tree/ui/components/tooltip";
import { EllipsisIcon } from "@learning-tree/ui/icons/ellipsis";
import { PencilIcon } from "@learning-tree/ui/icons/pencil";

const justBeforeMs = 499;
const showDelayMs = 500;

// userEvent は Testing Library の待ち（setTimeout）が偽の時計で進まず止まるので、操作は fireEvent と focus で起こす。
// jsdom の :focus-visible は :focus と同じに当たるので、focus をキーボードで移ったフォーカスとして扱う
beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

function wait(ms: number) {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
}

function focus(element: HTMLElement) {
  act(() => {
    element.focus();
  });
}

function hover(element: HTMLElement) {
  fireEvent.pointerEnter(element, { pointerType: "mouse" });
}

type Placement = { side?: "top" | "bottom"; align?: "start" | "center" | "end" };

function renderButton(placement: Placement = {}) {
  render(
    <>
      <button type="button">前</button>
      <Tooltip label="順番を1つ上げる" {...placement}>
        <button type="button" aria-label="順番を1つ上げる">
          ↑
        </button>
      </Tooltip>
    </>,
  );
  return {
    button: screen.getByRole("button", { name: "順番を1つ上げる" }),
    before: screen.getByRole("button", { name: "前" }),
  };
}

// 吹き出しは aria-hidden なので、role ではなく data-slot で探す
function bubble(): HTMLElement | null {
  return document.querySelector<HTMLElement>("[data-slot=tooltip-content]");
}

function shown(): boolean {
  return bubble() !== null;
}

describe("Tooltip", () => {
  it.each([
    { name: "マウスを乗せて0.5秒たつ前は出ない", start: hover, elapsedMs: justBeforeMs, want: false },
    { name: "マウスを乗せて0.5秒たつと出る", start: hover, elapsedMs: showDelayMs, want: true },
    { name: "キーボードでフォーカスして0.5秒たつ前は出ない", start: focus, elapsedMs: justBeforeMs, want: false },
    { name: "キーボードでフォーカスして0.5秒たつと出る", start: focus, elapsedMs: showDelayMs, want: true },
    {
      name: "指で触れても出ない",
      start: (element: HTMLElement) => {
        fireEvent.pointerEnter(element, { pointerType: "touch" });
      },
      elapsedMs: showDelayMs,
      want: false,
    },
  ])("$name", ({ start, elapsedMs, want }) => {
    const { button } = renderButton();
    start(button);
    wait(elapsedMs);
    expect(shown()).toBe(want);
    if (want) {
      expect(bubble()?.textContent).toBe("順番を1つ上げる");
    }
  });

  it.each([
    {
      name: "マウスが離れる",
      leave: (button: HTMLElement) => {
        fireEvent.pointerLeave(button, { pointerType: "mouse" });
      },
    },
    {
      name: "押す",
      leave: (button: HTMLElement) => {
        fireEvent.pointerDown(button, { pointerType: "mouse" });
      },
    },
    {
      name: "Esc を押す",
      leave: (button: HTMLElement) => {
        fireEvent.keyDown(button, { key: "Escape" });
      },
    },
    {
      name: "フォーカスが外へ出る",
      leave: (_button: HTMLElement, before: HTMLElement) => {
        focus(before);
      },
    },
  ])("$name と消える", ({ leave }) => {
    const { button, before } = renderButton();
    focus(button);
    hover(button);
    wait(showDelayMs);
    expect(shown()).toBe(true);
    leave(button, before);
    expect(shown()).toBe(false);
  });

  it.each([
    { name: "出ていないときは止めない", elapsedMs: 0, wantPrevented: false },
    { name: "出ているときは止める（周りの dialog を閉じない）", elapsedMs: showDelayMs, wantPrevented: true },
  ])("Esc の既定の動きを、$name", ({ elapsedMs, wantPrevented }) => {
    const { button } = renderButton();
    focus(button);
    wait(elapsedMs);
    // fireEvent は既定の動きが止められなかったときに true を返す
    expect(fireEvent.keyDown(button, { key: "Escape" })).toBe(!wantPrevented);
  });

  it.each([
    {
      name: "マウスで出した吹き出しを消し、既定の動きは止めない（周りの dialog も閉じる）",
      hovered: true,
      wantPrevented: false,
    },
    { name: "出ていないときは何もしない（周りの dialog は閉じる）", hovered: false, wantPrevented: false },
  ])("フォーカスが外にあるときの Esc は、$name", ({ hovered, wantPrevented }) => {
    const { button } = renderButton();
    if (hovered) {
      hover(button);
      wait(showDelayMs);
      expect(shown()).toBe(true);
    }
    expect(document.activeElement).toBe(document.body);
    expect(fireEvent.keyDown(document.body, { key: "Escape" })).toBe(!wantPrevented);
    wait(showDelayMs);
    expect(shown()).toBe(false);
  });

  it.each([
    { name: "吹き出しを消し、検索欄の文字を消す既定の動きは止めない", hovered: true },
    { name: "吹き出しが出ていなくても、既定の動きは止めない", hovered: false },
  ])("マウスを乗せたまま検索欄で Esc を押すと、$name", ({ hovered }) => {
    render(
      <>
        <input type="search" aria-label="さがす" defaultValue="abc" />
        <Tooltip label="Goのメニュー">
          <button type="button" aria-label="Goのメニュー">
            …
          </button>
        </Tooltip>
      </>,
    );
    const search = screen.getByRole("searchbox", { name: "さがす" });
    focus(search);
    if (hovered) {
      hover(screen.getByRole("button", { name: "Goのメニュー" }));
      wait(showDelayMs);
      expect(shown()).toBe(true);
    }
    // fireEvent は既定の動きが止められなかったときに true を返す（jsdom は検索欄の文字を消さないので、止めていないことを見る）
    expect(fireEvent.keyDown(search, { key: "Escape" })).toBe(true);
    expect(shown()).toBe(false);
  });
});

describe("Tooltip の見た目と読み上げ", () => {
  it("吹き出しは読み上げから隠し、名前はボタンの aria-label だけにする", () => {
    const { button } = renderButton();
    focus(button);
    wait(showDelayMs);
    expect(bubble()?.getAttribute("aria-hidden")).toBe("true");
    expect(screen.queryByRole("tooltip")).toBeNull();
    expect(screen.getAllByText("順番を1つ上げる")).toHaveLength(1);
    expect(button.getAttribute("aria-describedby")).toBeNull();
  });

  it("吹き出しの見た目", () => {
    const { button } = renderButton();
    focus(button);
    wait(showDelayMs);
    for (const name of [
      "bg-foreground",
      "text-background",
      "text-caption",
      "rounded-sm",
      "max-w-60",
      "z-20",
      "fixed",
    ]) {
      expect(bubble()?.classList).toContain(name);
    }
  });

  it("Menu を包むと、一覧が開いている間は出さず、閉じた後は出す", () => {
    render(
      <Tooltip label="Goのメニュー">
        <Menu label="Goのメニュー" icon={<EllipsisIcon />}>
          <MenuItem icon={<PencilIcon />}>直す</MenuItem>
        </Menu>
      </Tooltip>,
    );
    const trigger = screen.getByRole("button", { name: "Goのメニュー" });
    focus(trigger);
    hover(trigger);
    fireEvent.keyDown(trigger, { key: "ArrowDown" });
    wait(showDelayMs);
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "直す" }));
    expect(shown()).toBe(false);
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    fireEvent.pointerLeave(trigger, { pointerType: "mouse" });
    hover(trigger);
    wait(showDelayMs);
    expect(shown()).toBe(true);
  });
});

// 置き場所の確かめに使う窓と吹き出しの大きさと、吹き出しと包む枠の間（mt-1・-mt-1 の 4px）。jsdom は配置を計算しないので差し替える
const view = { width: 1280, height: 720 } as const;
const bubbleSize = { width: 120, height: 30 } as const;
const gapPx = 4;

type Rect = { left: number; top: number; width: number; height: number };

// 包む枠は wrapper の位置に置き、吹き出しは style の left と top に、side の余白（mt-1 か -mt-1）を足した所にあるとみなす
function fakeLayout(wrapper: Rect) {
  vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(bubbleSize.width);
  vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockReturnValue(bubbleSize.height);
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function rect(this: HTMLElement) {
    if (this.dataset.slot === "tooltip-content") {
      const margin = this.classList.contains("mt-1") ? gapPx : -gapPx;
      const left = Number(this.style.getPropertyValue("left").replace("px", ""));
      const top = Number(this.style.getPropertyValue("top").replace("px", "")) + margin;
      return DOMRect.fromRect({ x: left, y: top, ...bubbleSize });
    }
    return DOMRect.fromRect({ x: wrapper.left, y: wrapper.top, width: wrapper.width, height: wrapper.height });
  });
  vi.spyOn(globalThis, "innerWidth", "get").mockReturnValue(view.width);
  vi.spyOn(globalThis, "innerHeight", "get").mockReturnValue(view.height);
}

function renderPlaced(placement: Placement) {
  focus(renderButton(placement).button);
  wait(showDelayMs);
  const placed = bubble()?.getBoundingClientRect();
  return { left: placed?.left, top: placed?.top };
}

const middle = { left: 600, top: 300, width: 44, height: 44 } as const;

describe("Tooltip の置き場所", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it.each([
    { name: "既定は上の真ん中", props: {}, wrapper: middle, want: { left: 562, top: 266 } },
    {
      name: "下の左端",
      props: { side: "bottom", align: "start" } as const,
      wrapper: middle,
      want: { left: 600, top: 348 },
    },
    {
      name: "下の右端",
      props: { side: "bottom", align: "end" } as const,
      wrapper: middle,
      want: { left: 524, top: 348 },
    },
    {
      name: "窓の右の端からはみ出すときは、右の端に寄せる",
      props: { side: "bottom", align: "start" } as const,
      wrapper: { ...middle, left: 1236 },
      want: { left: 1160, top: 348 },
    },
    {
      name: "窓の左の端からはみ出すときは、左の端に寄せる",
      props: {},
      wrapper: { ...middle, left: 0 },
      want: { left: 0, top: 266 },
    },
    {
      name: "下の窓の端に入りきらないときは、上に置く",
      props: { side: "bottom", align: "start" } as const,
      wrapper: { ...middle, top: 676 },
      want: { left: 600, top: 642 },
    },
    {
      name: "上の窓の端に入りきらないときは、下に置く",
      props: {},
      wrapper: { ...middle, top: 0 },
      want: { left: 562, top: 48 },
    },
  ])("$name", ({ props, wrapper, want }) => {
    fakeLayout(wrapper);
    expect(renderPlaced(props)).toEqual(want);
  });

  it.each([
    { name: "画面を送る", event: "scroll" },
    { name: "窓の大きさが変わる", event: "resize" },
  ])("$name と消える", ({ event }) => {
    const { button } = renderButton();
    hover(button);
    wait(showDelayMs);
    expect(shown()).toBe(true);
    act(() => {
      (event === "scroll" ? document : globalThis).dispatchEvent(new Event(event));
    });
    expect(shown()).toBe(false);
  });
});
