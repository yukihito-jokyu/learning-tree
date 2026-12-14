import { cleanup, fireEvent, render } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { BandMapLane } from "@learning-tree/ui/map/band-map";
import { BandMap } from "@learning-tree/ui/map/band-map";

afterEach(cleanup);

const cutAtMs = 30_000;
const jpeg = "data:image/jpeg;base64,AAAA";

function lane(fields: Partial<BandMapLane> & { id: string }): BandMapLane {
  return {
    parentId: null,
    depth: 0,
    // 帯の長さの下限（640px）でちょうど 1秒 2px になる長さ。時刻の x は秒数の2倍になる
    lengthMs: 320_000,
    making: false,
    playing: false,
    watched: [],
    headMs: null,
    cuts: [],
    header: fields.id,
    menu: null,
    playLabel: `${fields.id}を再生する`,
    image: { src: null, text: `${fields.id}の題` },
    ...fields,
  };
}

// 画面の画像の箱（foreignObject）を、出した順に返す
function imageBoxes(container: HTMLElement) {
  return [...container.querySelectorAll('[data-slot="band-map-image"]')].map((slot) => {
    const box = slot.parentElement;
    return {
      at: ["x", "y", "width", "height"].map((name) => box?.getAttribute(name)).join(","),
      text: slot.textContent,
      src: slot.querySelector("img")?.getAttribute("src") ?? null,
      slot,
      box,
    };
  });
}

function renderMap(lanes: BandMapLane[], onPlay = vi.fn<(laneId: string, atMs: number) => void>()) {
  return render(<BandMap lanes={lanes} onPlay={onPlay} />);
}

const cut = (fields: { atMs: number; src: string | null }) => ({
  id: "child",
  atMs: fields.atMs,
  time: "0:30",
  label: "「EOF」0:30 から再生する",
  fold: null,
  image: { src: fields.src, text: "EOF" },
  selected: false,
});

describe("BandMap の画面の画像", () => {
  it("帯の始まりに始まりの画像を、切り出し点に切り出し点の画像を重ね、始まりを大きく出す", () => {
    const root = lane({
      id: "root",
      image: { src: jpeg, text: "root の題" },
      cuts: [
        {
          id: "child",
          atMs: cutAtMs,
          time: "0:30",
          label: "「EOF」0:30 から再生する",
          fold: null,
          image: { src: jpeg, text: "EOF" },
          selected: false,
        },
      ],
    });
    const child = lane({ id: "child", parentId: "root", depth: 1, lengthMs: 20_000 });
    const { container } = renderMap([root, child]);

    // 元の動画の始まりは帯の左端（0px）、段の上端（9px）から 32px 下に 192×108。切り出し点は 60px を中心に 128×72 で、
    // 帯の中心（9 + 86 = 95px）にそろえる。派生の始まりは帯の左端（60px）から 24px 左に寄せ、2段目（9 + 156 + 32 = 197px）に置く
    expect(imageBoxes(container).map((image) => image.at)).toEqual(["0,41,192,108", "0,59,128,72", "36,197,192,108"]);
    expect(imageBoxes(container).map((image) => image.src)).toEqual([jpeg, jpeg, null]);
  });

  it("画像がまだ無い帯と切り出し点は、画像の場所に題と用語を文字で出す", () => {
    const root = lane({
      id: "root",
      cuts: [
        {
          id: "child",
          atMs: cutAtMs,
          time: "0:30",
          label: "「EOF」0:30 から再生する",
          fold: null,
          image: { src: null, text: "EOF" },
          selected: false,
        },
      ],
    });
    const { container } = renderMap([root]);

    expect(imageBoxes(container).map((image) => [image.text, image.src])).toEqual([
      ["rootの題", null],
      ["EOF", null],
    ]);
  });

  it("始まりの画像は押すと始まりから再生し、読み上げず Tab でも止まらない。帯のボタンは画像の上に描いてフォーカスの輪を隠さない", () => {
    const onPlay = vi.fn<(laneId: string, atMs: number) => void>();
    const { container, getByRole } = renderMap([lane({ id: "root", image: { src: jpeg, text: "root の題" } })], onPlay);
    const [start] = imageBoxes(container);

    expect(start?.slot.tagName).toBe("BUTTON");
    expect(start?.slot.getAttribute("aria-hidden")).toBe("true");
    expect(start?.slot.getAttribute("tabindex")).toBe("-1");
    expect(start?.box?.classList).not.toContain("pointer-events-none");
    if (start === undefined) {
      throw new Error("始まりの画像が無い");
    }
    fireEvent.click(start.slot);
    expect(onPlay).toHaveBeenCalledWith("root", 0);

    // 帯のボタンは画像より後に描く（SVG は後に描いたものが上になる）
    const band = getByRole("button", { name: "rootを再生する" });
    expect(start?.slot.compareDocumentPosition(band) ?? 0).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
  });

  it("作成中の帯の始まりの画像と切り出し点の画像は、押しても何も起きない絵にし、押下を下の始まりの画像へ通さない", () => {
    const onPlay = vi.fn<(laneId: string, atMs: number) => void>();
    const { container } = renderMap(
      [
        lane({ id: "root", cuts: [cut({ atMs: cutAtMs, src: jpeg })] }),
        lane({ id: "making", making: true, playLabel: null }),
      ],
      onPlay,
    );
    const [, cutImage, making] = imageBoxes(container);

    for (const image of [cutImage, making]) {
      expect(image?.slot.tagName).toBe("DIV");
      expect(image?.box?.classList).not.toContain("pointer-events-none");
      if (image !== undefined) {
        fireEvent.click(image.slot);
      }
    }
    expect(onPlay).not.toHaveBeenCalled();
  });

  it("始まりの画像は、マウスで押してもフォーカスを受けない（読み上げない要素にフォーカスを残さない）", () => {
    const { container } = renderMap([lane({ id: "root", image: { src: jpeg, text: "root の題" } })]);
    const [start] = imageBoxes(container);
    if (start === undefined) {
      throw new Error("始まりの画像が無い");
    }

    // mousedown の既定（押したボタンへフォーカスを移す）を止める。fireEvent は既定を止めたら false を返す
    expect(fireEvent.mouseDown(start.slot)).toBe(false);
    expect(document.activeElement).not.toBe(start.slot);
  });

  it("切り出し点の画像の右端までマップの幅に入れる（帯の終わり近くの切り出し点の枝を閉じていても切れない）", () => {
    // 600秒の帯（1200px）の 595秒（1190px）の切り出し点。画像の右端は 1190 + 64 = 1254px、余白を足して 1278px
    const { container } = renderMap([
      lane({ id: "root", lengthMs: 600_000, cuts: [cut({ atMs: 595_000, src: null })] }),
    ]);

    expect(container.querySelector("svg")?.getAttribute("width")).toBe("1278");
  });

  it.each([
    { name: "ふつうの帯は hairline の縁", fields: {}, want: "border-border" },
    { name: "再生中の帯はブランドの青の縁", fields: { playing: true }, want: "border-primary" },
    { name: "作成中の帯は灰色の点線の縁", fields: { making: true, playLabel: null }, want: "border-dashed" },
  ])("$name", ({ fields, want }) => {
    const { container } = renderMap([lane({ id: "root", ...fields })]);

    expect(imageBoxes(container)[0]?.slot.classList).toContain(want);
  });

  it("切り出し点の画像はリンクの青の縁にする", () => {
    const root = lane({
      id: "root",
      cuts: [
        {
          id: "child",
          atMs: cutAtMs,
          time: "0:30",
          label: "「EOF」0:30 から再生する",
          fold: null,
          image: { src: null, text: "EOF" },
          selected: false,
        },
      ],
    });
    const { container } = renderMap([root]);

    expect(imageBoxes(container)[1]?.slot.classList).toContain("border-link");
  });
});
