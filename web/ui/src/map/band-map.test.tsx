import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Menu, MenuItem } from "@learning-tree/ui/components/menu";
import { EllipsisIcon } from "@learning-tree/ui/icons/ellipsis";
import { PencilIcon } from "@learning-tree/ui/icons/pencil";
import type { BandMapLane } from "@learning-tree/ui/map/band-map";
import { BandMap } from "@learning-tree/ui/map/band-map";

afterEach(cleanup);

// 切り出し点の時刻
const cutAtMs = 30_000;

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

const root = lane({
  id: "root",
  watched: [{ startMs: 0, endMs: 15_000 }],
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
    // 帯の中心は、マップの上の余白（「…」がはみ出す 9px）と段の中の 86px で 95px。24px の高さで 83px から
    expect([target?.getAttribute("y"), target?.getAttribute("height")]).toEqual(["83", "24"]);
  });

  it("再生した部分をブランドの青で塗り、派生へ親から枝の線を引く", () => {
    const { container } = render(
      <BandMap lanes={[root, child]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );
    const watched = container.querySelectorAll("rect.fill-primary");
    expect(watched).toHaveLength(1);
    // 15秒を 2px/秒で 30px
    expect(watched.item(0).getAttribute("width")).toBe("30");
    const lines = container.querySelectorAll("path.stroke-muted-foreground");
    expect(lines).toHaveLength(1);
    // 30秒の 60px で、親の切り出し点の画像の下端（9 + 86 + 36 = 131px）から派生の始まりの画像の上端（9 + 156 + 32 = 197px）へ下ろす
    expect(lines.item(0).getAttribute("d")).toBe("M60 131V197");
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

// 帯の上の行の題の右に置く「…」。項目を選ぶと onSelect を呼ぶ
function menu(id: string, onSelect: () => void = vi.fn<() => void>()) {
  return (
    <Menu align="start" label={`${id}のメニュー`} icon={<EllipsisIcon />}>
      <MenuItem icon={<PencilIcon />} onClick={onSelect}>
        {`${id}の名前を変える`}
      </MenuItem>
    </Menu>
  );
}

describe("BandMap の選んでいる切り出し点", () => {
  it.each([
    {
      name: "選んでいる切り出し点は、輪の縁を濃い青・地をブランドの青にし、用語の印をリンクの青で出す",
      selected: true,
      wantRing: ["border-brand-edge", "bg-primary"],
      wantTerm: "text-link",
      wantCurrent: "true",
    },
    {
      name: "選んでいない切り出し点は、輪の縁をブランドの青・地をカードの色にし、用語の印は文字の色のまま",
      selected: false,
      wantRing: ["border-primary", "bg-card"],
      wantTerm: "text-foreground",
      wantCurrent: null,
    },
  ])("$name", ({ selected, wantRing, wantTerm, wantCurrent }) => {
    const cuts = root.cuts.map((cut) => ({ ...cut, selected }));
    const { container } = render(
      <BandMap lanes={[{ ...root, cuts }, child]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );
    const button = screen.getByRole("button", { name: "「EOF」0:30 から再生する" });
    const ring = button.querySelector("span");
    expect([...(ring?.classList ?? [])]).toEqual(expect.arrayContaining(wantRing));
    // 選んでいる切り出し点と用語の印に黒（foreground）を使わない
    expect(selected && ring?.className.includes("foreground")).toBe(false);
    expect(button.getAttribute("aria-current")).toBe(wantCurrent);
    const term = [...container.querySelectorAll('[data-slot="band-map-image"] p')].find(
      (item) => item.textContent === "EOF",
    );
    expect(term?.classList).toContain(wantTerm);
  });
});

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
    expect(["x", "y", "width", "height"].map((name) => cut?.getAttribute(name))).toEqual(["44", "79", "32", "32"]);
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
    expect(screen.getByRole("button", { name: "rootのメニュー" }).closest(".pointer-events-auto")).not.toBeNull();
  });

  it("「…」の一覧は「…」の左にそろえて右へ開き、題は一覧の幅を残して切る（一覧が行の箱の左右で切れない）", async () => {
    const user = userEvent.setup();
    render(
      <BandMap lanes={[{ ...root, menu: menu("root") }]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );

    const trigger = screen.getByRole("button", { name: "rootのメニュー" });
    trigger.getBoundingClientRect = () => DOMRect.fromRect({ x: 300, y: 0, width: 44, height: 44 });
    await user.click(trigger);
    expect(screen.getByRole("menu", { name: "rootのメニュー" }).style.left).toBe("300px");
    expect(screen.getByText("root").classList).toContain("max-w-[calc(100%-14rem)]");
  });

  it("マップの幅は、帯の上の行の幅の下限（480px）に「…」の一覧の分（224px）を足した幅より狭くしない", () => {
    const { container } = render(
      <BandMap lanes={[root, child]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );
    // 派生の帯は 30秒（60px）から始まるので、60 + 480 + 224 = 764px
    expect(container.querySelector("svg")?.getAttribute("width")).toBe("764");
  });

  // 600秒の帯（1200px）を、画面の x=100 から幅 1200px に出したとき。始まりの画像は帯の左端から 192px まで重なる
  const bandLeft = 100;
  it.each([
    { name: "帯の真ん中を押すと、その位置の時刻から", offset: 600, want: 300_000 },
    { name: "始まりの画像の右端から先は、その位置の時刻から", offset: 192, want: 96_000 },
    { name: "始まりの画像に重なる所を押すと、画像を押したのと同じく始まりから", offset: 150, want: 0 },
  ])("$name 再生を頼む", ({ offset, want }) => {
    const onPlay = vi.fn<(laneId: string, atMs: number) => void>();
    render(<BandMap lanes={[lane({ id: "long", lengthMs: 600_000 })]} onPlay={onPlay} />);
    const band = screen.getByRole("button", { name: "longを再生する" });
    band.getBoundingClientRect = () => DOMRect.fromRect({ x: bandLeft, y: 0, width: 1200, height: 28 });
    fireEvent.click(band, { detail: 1, clientX: bandLeft + offset });
    expect(onPlay).toHaveBeenCalledWith("long", want);
  });
});

describe("BandMap の動画のメニューのキー", () => {
  it.each([
    { name: "帯で Shift+F10", target: "rootを再生する", keys: "{Shift>}{F10}{/Shift}" },
    { name: "帯で ContextMenu キー", target: "rootを再生する", keys: "{ContextMenu}" },
    { name: "切り出し点で Shift+F10", target: "「EOF」0:30 から再生する", keys: "{Shift>}{F10}{/Shift}" },
    { name: "切り出し点で ContextMenu キー", target: "「EOF」0:30 から再生する", keys: "{ContextMenu}" },
  ])("$name を押すとその段の「…」を開いて最初の項目へ移り、Esc で押した所へ戻る", async ({ target, keys }) => {
    const user = userEvent.setup();
    render(
      <BandMap
        lanes={[
          { ...root, menu: menu("root") },
          { ...child, menu: menu("child") },
        ]}
        onPlay={vi.fn<(laneId: string, atMs: number) => void>()}
      />,
    );
    const from = screen.getByRole("button", { name: target });
    from.focus();

    await user.keyboard(keys);
    expect(screen.getByRole("menu", { name: "rootのメニュー" })).toBeDefined();
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "rootの名前を変える" }));

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(from);
  });

  it("開いた一覧で項目を選ぶと、項目の操作をしてから押した帯へ戻る", async () => {
    const onSelect = vi.fn<() => void>();
    const user = userEvent.setup();
    render(
      <BandMap
        lanes={[{ ...root, menu: menu("root", onSelect) }]}
        onPlay={vi.fn<(laneId: string, atMs: number) => void>()}
      />,
    );
    const band = screen.getByRole("button", { name: "rootを再生する" });
    band.focus();

    await user.keyboard("{Shift>}{F10}{/Shift}");
    await user.keyboard("{Enter}");
    expect(onSelect).toHaveBeenCalledOnce();
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(band);
  });

  it("「…」の無い段と、Shift の無い F10 では何も開かない", async () => {
    const onPlay = vi.fn<(laneId: string, atMs: number) => void>();
    const user = userEvent.setup();
    render(<BandMap lanes={[root, { ...child, menu: menu("child") }]} onPlay={onPlay} />);
    screen.getByRole("button", { name: "rootを再生する" }).focus();
    await user.keyboard("{Shift>}{F10}{/Shift}");
    screen.getByRole("button", { name: "childを再生する" }).focus();
    await user.keyboard("{F10}");
    expect(screen.queryByRole("menu")).toBeNull();
    expect(onPlay).not.toHaveBeenCalled();
  });
});
