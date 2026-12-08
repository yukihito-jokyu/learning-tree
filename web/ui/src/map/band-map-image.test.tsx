import { cleanup, render } from "@testing-library/react";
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
    offsetMs: 0,
    lengthMs: 60_000,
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

function renderMap(lanes: BandMapLane[]) {
  return render(<BandMap lanes={lanes} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />);
}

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
        },
      ],
    });
    const child = lane({ id: "child", parentId: "root", depth: 1, offsetMs: cutAtMs, lengthMs: 20_000 });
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
        },
      ],
    });
    const { container } = renderMap([root]);

    expect(imageBoxes(container).map((image) => [image.text, image.src])).toEqual([
      ["rootの題", null],
      ["EOF", null],
    ]);
  });

  it("画像は押せない絵にして読み上げず、押すと下の帯が受ける", () => {
    const { container } = renderMap([lane({ id: "root", image: { src: jpeg, text: "root の題" } })]);
    const [start] = imageBoxes(container);

    expect(start?.box?.classList).toContain("pointer-events-none");
    expect(start?.slot.getAttribute("aria-hidden")).toBe("true");
    expect(start?.slot.querySelector("img")?.getAttribute("alt")).toBe("");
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
        },
      ],
    });
    const { container } = renderMap([root]);

    expect(imageBoxes(container)[1]?.slot.classList).toContain("border-link");
  });
});
