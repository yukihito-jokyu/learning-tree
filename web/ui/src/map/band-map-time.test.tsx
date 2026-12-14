import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { BandMapLane } from "@learning-tree/ui/map/band-map";
import { BandMap } from "@learning-tree/ui/map/band-map";

afterEach(cleanup);

// 切り出し点の押せるボタンの箱の幅の半分（ボタンの 12px とフォーカスの輪の 4px）
const cutBoxHalf = 16;

function lane(fields: Partial<BandMapLane> & { id: string }): BandMapLane {
  return {
    parentId: null,
    depth: 0,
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

// 帯の長さは画面の都合で決め、再生の時刻と切り出し点の時刻はその帯の上に秒の割合で当てはめる。画像は飾りで、
// 帯の押せる範囲と切り出し点の位置を変えない（人が決めた（2026-12-14、会話で答えた））
describe("BandMap の帯の上の時刻", () => {
  // 25秒の帯（下限の 640px）を、画面の x=100 から出したとき。始まりの画像（192px）は帯の左端から重なる
  const bandLeft = 100;
  it.each([
    { name: "始まりの画像に重なる所を押しても、その位置の時刻から", offset: 64, want: 2500 },
    { name: "帯の真ん中を押すと、真ん中の時刻から", offset: 320, want: 12_500 },
    { name: "帯の右端を押すと、終わりの時刻から", offset: 640, want: 25_000 },
  ])("$name 再生を頼む", ({ offset, want }) => {
    const onPlay = vi.fn<(laneId: string, atMs: number) => void>();
    render(<BandMap lanes={[lane({ id: "short", lengthMs: 25_000 })]} onPlay={onPlay} />);
    const band = screen.getByRole("button", { name: "shortを再生する" });
    expect(band.parentElement?.getAttribute("width")).toBe("640");
    band.getBoundingClientRect = () => DOMRect.fromRect({ x: bandLeft, y: 0, width: 640, height: 28 });
    fireEvent.click(band, { detail: 1, clientX: bandLeft + offset });
    expect(onPlay).toHaveBeenCalledWith("short", want);
  });

  it.each([
    { name: "0:25 の動画の 0:10", lengthMs: 25_000, atMs: 10_000, wantWidth: "640", wantX: 256 },
    { name: "8:24 の動画の 2:14", lengthMs: 504_000, atMs: 134_000, wantWidth: "1008", wantX: 268 },
  ])(
    "$name の切り出し点は、帯の上の「時刻 ÷ 長さ」の割合の所に置き、画像があっても動かさない",
    ({ lengthMs, atMs, wantWidth, wantX }) => {
      const withImages = lane({
        id: "r",
        lengthMs,
        image: { src: "data:image/jpeg;base64,AA==", text: "r" },
        cuts: [
          {
            id: "c",
            atMs,
            time: "t",
            label: "切り出し点",
            fold: null,
            image: { src: "data:image/jpeg;base64,AA==", text: "c" },
            selected: false,
          },
        ],
      });
      const { container } = render(
        <BandMap lanes={[withImages]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
      );
      expect(container.querySelector(":scope svg > g > rect")?.getAttribute("width")).toBe(wantWidth);
      // 押せるボタンの箱は輪の真ん中から、ボタンの半分（12px）とフォーカスの輪の分（4px）だけ左
      const cut = screen.getByRole("button", { name: "切り出し点" }).parentElement;
      expect(Number(cut?.getAttribute("x")) + cutBoxHalf).toBe(wantX);
    },
  );
});
