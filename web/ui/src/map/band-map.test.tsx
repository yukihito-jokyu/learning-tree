import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { BandMapLane } from "@learning-tree/ui/map/band-map";
import { BandMap } from "@learning-tree/ui/map/band-map";

afterEach(cleanup);

// 切り出し点の時刻と、帯を押す位置（帯の幅の4分の1）の時刻
const cutAtMs = 30_000;
const quarterMs = 15_000;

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
    ...fields,
  };
}

const root = lane({
  id: "root",
  watched: [{ startMs: 0, endMs: 15_000 }],
  cuts: [{ id: "child", atMs: cutAtMs, time: "0:30", label: "「EOF」0:30 から再生する" }],
});
const child = lane({ id: "child", parentId: "root", depth: 1, offsetMs: 30_000, lengthMs: 20_000 });
const making = lane({ id: "making", parentId: "root", depth: 1, offsetMs: 10_000, making: true, playLabel: null });

describe("BandMap の帯", () => {
  it.each([
    {
      name: "元の動画は太く、薄い青の地に枠を引く",
      target: root,
      wantClass: "fill-muted",
      wantHeight: "28",
      wantDash: null,
    },
    { name: "派生は細くする", target: child, wantClass: "fill-muted", wantHeight: "20", wantDash: null },
    {
      name: "作成中は灰色の点線にする",
      target: making,
      wantClass: "stroke-muted-foreground",
      wantHeight: "20",
      wantDash: "6 4",
    },
  ])("$name", ({ target, wantClass, wantHeight, wantDash }) => {
    const { container } = render(
      <BandMap lanes={[root, child, making]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );
    const index = [root, child, making].indexOf(target);
    const band = container.querySelectorAll(":scope svg > g > rect").item(index);
    expect(band.classList).toContain(wantClass);
    expect(band.getAttribute("height")).toBe(wantHeight);
    expect(band.getAttribute("stroke-dasharray")).toBe(wantDash);
  });

  it.each([
    { depth: 2, want: "14" },
    { depth: 3, want: "10" },
    { depth: 4, want: "8" },
    { depth: 6, want: "8" },
  ])("深さ $depth の帯は $want px（深いほど細くし、8px で止める）", ({ depth, want }) => {
    const { container } = render(
      <BandMap lanes={[lane({ id: "deep", depth })]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );
    expect(container.querySelector(":scope svg > g > rect")?.getAttribute("height")).toBe(want);
  });

  it("細い帯でも、押せる高さは帯の中心に合わせて 24px にする", () => {
    render(
      <BandMap lanes={[lane({ id: "deep", depth: 4 })]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );
    const target = screen.getByRole("button", { name: "deepを再生する" }).parentElement;
    // 帯の中心は、マップの上の余白（「…」がはみ出す 9px）と段の中の 44px で 53px。24px の高さで 41px から
    expect([target?.getAttribute("y"), target?.getAttribute("height")]).toEqual(["41", "24"]);
  });

  it("再生した部分をブランドの青で塗り、派生へ親から枝の線を引く", () => {
    const { container } = render(
      <BandMap lanes={[root, child]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );
    const watched = container.querySelectorAll("rect.fill-primary");
    expect(watched).toHaveLength(1);
    // 15秒を 2px/秒で 30px
    expect(watched.item(0).getAttribute("width")).toBe("30");
    const lines = container.querySelectorAll("line");
    expect(lines).toHaveLength(1);
    expect(lines.item(0).getAttribute("x1")).toBe("60");
  });

  it("再生中の帯は枠をブランドの青にし、再生位置の印を濃い青で出す", () => {
    const { container } = render(
      <BandMap
        lanes={[{ ...root, playing: true, headMs: 5000 }]}
        onPlay={vi.fn<(laneId: string, atMs: number) => void>()}
      />,
    );
    expect(container.querySelector("g > rect")?.classList).toContain("stroke-primary");
    expect(container.querySelectorAll("rect.fill-brand-edge")).toHaveLength(1);
  });
});

// 帯の上の行の右に置く「…」の代わり
function menu(id: string) {
  return (
    <button type="button" aria-label={`${id}のメニュー`}>
      …
    </button>
  );
}

describe("BandMap の操作", () => {
  it("Tab で帯と切り出し点を上から順に移れ、Enter で再生を頼む。作成中の帯は押せない", async () => {
    const onPlay = vi.fn<(laneId: string, atMs: number) => void>();
    const user = userEvent.setup();
    render(<BandMap lanes={[root, child, making]} onPlay={onPlay} />);

    const names = screen.getAllByRole("button").map((button) => button.getAttribute("aria-label"));
    expect(names).toEqual(["rootを再生する", "「EOF」0:30 から再生する", "childを再生する"]);

    await user.tab();
    await user.keyboard("{Enter}");
    await user.tab();
    await user.keyboard("{Enter}");
    expect(onPlay.mock.calls).toEqual([
      ["root", 0],
      ["root", cutAtMs],
    ]);
  });

  it("切り出し点の押せる所は輪の周りの 24px だけにし、時刻の文は押せない（輪の右の帯は帯のボタンが受ける）", () => {
    const { container } = render(
      <BandMap lanes={[root, child]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );
    const button = screen.getByRole("button", { name: "「EOF」0:30 から再生する" });
    const cut = button.parentElement;
    // 切り出し点は 30秒で 60px。押せるボタンは 24px（size-6）で、箱はフォーカスの輪の分だけ周りに 4px 広げて押せなくする
    expect(["x", "y", "width", "height"].map((name) => cut?.getAttribute(name))).toEqual(["44", "37", "32", "32"]);
    expect(cut?.classList).toContain("pointer-events-none");
    expect(button.classList).toContain("size-6");
    expect(button.classList).toContain("pointer-events-auto");
    expect(button.classList).toContain("focus-visible:ring-offset-2");
    const time = [...container.querySelectorAll("foreignObject")].find((item) => item.textContent === "0:30");
    expect(time?.classList).toContain("pointer-events-none");
    expect(time?.querySelector("button")).toBeNull();
  });

  it("「…」は段の中で帯と切り出し点の後に Tab で移れ、行の箱は押せない（下の帯が受ける）", () => {
    const { container } = render(
      <BandMap
        lanes={[
          { ...root, menu: menu("root") },
          { ...child, menu: menu("child") },
        ]}
        onPlay={vi.fn<(laneId: string, atMs: number) => void>()}
      />,
    );

    const names = screen.getAllByRole("button").map((button) => button.getAttribute("aria-label"));
    expect(names).toEqual([
      "rootを再生する",
      "「EOF」0:30 から再生する",
      "rootのメニュー",
      "childを再生する",
      "childのメニュー",
    ]);
    // 行の箱は段の中で最後に描き（Menu の一覧を下の帯の上に出す）、段の上端から「…」のはみ出す分だけ上に置く
    const header = container.querySelector(":scope svg > g")?.lastElementChild;
    expect(header?.tagName).toBe("foreignObject");
    expect(header?.getAttribute("y")).toBe("0");
    expect(header?.classList).toContain("pointer-events-none");
    expect(screen.getByRole("button", { name: "rootのメニュー" }).parentElement?.classList).toContain(
      "pointer-events-auto",
    );
  });

  it("帯を押した位置の時刻から再生を頼む", () => {
    const onPlay = vi.fn<(laneId: string, atMs: number) => void>();
    render(<BandMap lanes={[root]} onPlay={onPlay} />);
    const band = screen.getByRole("button", { name: "rootを再生する" });
    band.getBoundingClientRect = () => DOMRect.fromRect({ x: 100, y: 0, width: 120, height: 28 });
    fireEvent.click(band, { detail: 1, clientX: 130 });
    expect(onPlay).toHaveBeenCalledWith("root", quarterMs);
  });
});
