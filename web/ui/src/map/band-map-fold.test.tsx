import { cleanup, render, screen } from "@testing-library/react";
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

const child = lane({ id: "child", parentId: "root", depth: 1, offsetMs: 30_000, lengthMs: 20_000 });

// 帯の上の行の題の右に置く「…」
function menu(id: string) {
  return (
    <Menu align="start" label={`${id}のメニュー`} icon={<EllipsisIcon />}>
      <MenuItem icon={<PencilIcon />} onClick={vi.fn<() => void>()}>
        {`${id}の名前を変える`}
      </MenuItem>
    </Menu>
  );
}

// 枝の開き閉じを持つ元の動画の段。collapsed なら閉じていて、派生の段は使う側が渡さない
function foldedRoot(collapsed: boolean, onToggle: () => void = vi.fn<() => void>()): BandMapLane {
  const label = collapsed ? "「EOF」の枝を開く（隠れている派生 3本）" : "「EOF」の枝を閉じる";
  return lane({
    id: "root",
    cuts: [
      {
        id: "child",
        atMs: cutAtMs,
        time: "0:30",
        label: "「EOF」0:30 から再生する",
        fold: { collapsed, hiddenCount: 3, label, onToggle },
        image: { src: null, text: "EOF" },
        selected: false,
      },
    ],
    menu: menu("root"),
  });
}

// 切り出し点の 8秒後（16px。ボタンの 28px より近い）と、その 40秒後
const nearAtMs = 38_000;
const farAtMs = 78_000;

// 閉じている枝を持つ切り出し点
function closedCut(term: string, atMs: number, time: string): BandMapLane["cuts"][number] {
  return {
    id: term,
    atMs,
    time,
    label: `「${term}」${time} から再生する`,
    fold: {
      collapsed: true,
      hiddenCount: 1,
      label: `「${term}」の枝を開く（隠れている派生 1本）`,
      onToggle: vi.fn<() => void>(),
    },
    image: { src: null, text: term },
    selected: false,
  };
}

// closedCut の開き閉じのボタンの箱の左端と、時刻の文の箱の幅
function foldBoxX(term: string) {
  return screen
    .getByRole("button", { name: `「${term}」の枝を開く（隠れている派生 1本）` })
    .closest("foreignObject")
    ?.getAttribute("x");
}

function timeWidth(time: string) {
  return screen.getByText(time).closest("foreignObject")?.getAttribute("width");
}

// 8:24 の動画と、その 8:16・8:20・8:21・8:22・8:23 の切り出し点
const endLengthMs = 504_000;
const endFirstMs = 496_000;
const endSecondMs = 500_000;
const endFourthMs = 501_000;
const endFifthMs = 502_000;
const endThirdMs = 503_000;
// 切り出し点の 1秒後と 2秒後
const secondAtMs = 31_000;
const thirdAtMs = 32_000;

// 線の両端（x1,y1,x2,y2）
function lineEnds(line: Element) {
  return ["x1", "y1", "x2", "y2"].map((name) => line.getAttribute(name)).join(",");
}

// 開いている枝
function openFold(term: string) {
  return { collapsed: false, hiddenCount: 1, label: `「${term}」の枝を閉じる`, onToggle: vi.fn<() => void>() };
}

describe("BandMap の枝の開き閉じ", () => {
  it("開いている枝は下向きの矢印を出し、Tab で切り出し点の次に移れて、Enter で閉じるよう頼む", async () => {
    const onToggle = vi.fn<() => void>();
    const user = userEvent.setup();
    render(
      <BandMap lanes={[foldedRoot(false, onToggle), child]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />,
    );

    const fold = screen.getByRole("button", { name: "「EOF」の枝を閉じる" });
    expect(fold.getAttribute("aria-expanded")).toBe("true");
    expect(fold.querySelector("svg")).not.toBeNull();

    await user.tab();
    await user.tab();
    await user.tab();
    expect(document.activeElement).toBe(fold);
    await user.keyboard("{Enter}");
    expect(onToggle).toHaveBeenCalledOnce();
  });

  it("閉じている枝は隠れている本数を出し、押すと開くよう頼む", async () => {
    const onToggle = vi.fn<() => void>();
    const user = userEvent.setup();
    render(<BandMap lanes={[foldedRoot(true, onToggle)]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />);

    const fold = screen.getByRole("button", { name: "「EOF」の枝を開く（隠れている派生 3本）" });
    expect(fold.getAttribute("aria-expanded")).toBe("false");
    expect(fold.textContent).toBe("+3");

    await user.click(fold);
    expect(onToggle).toHaveBeenCalledOnce();
  });

  it("開き閉じのボタンは切り出し点の真下に置き、時刻の文をその右に出す", () => {
    render(<BandMap lanes={[foldedRoot(true)]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />);

    const box = screen
      .getByRole("button", { name: "「EOF」の枝を開く（隠れている派生 3本）" })
      .closest("foreignObject");
    const time = screen.getByText("0:30").closest("foreignObject");
    // 切り出し点は 30秒を 2px/秒で 60px。切り出し点の画像の下端は 9 + 86 + 36 = 131px で、4px 空けた 135px からボタンを置く
    // （輪の分の 4px を広げる）
    expect([box?.getAttribute("x"), box?.getAttribute("y"), box?.getAttribute("width")]).toEqual(["42", "131", "36"]);
    // 時刻の文はボタンの右端（74px）から 4px 空け、ボタンの上下の真ん中（135 + 14 = 149px）にそろえる
    expect([time?.getAttribute("x"), time?.getAttribute("y")]).toEqual(["78", "139"]);
  });

  it("切り出し点が近くて開き閉じのボタンが重なるときは、後のボタンを右に寄せ、前の時刻の文は入らないので出さない", () => {
    const root = lane({
      id: "root",
      lengthMs: 120_000,
      cuts: [
        closedCut("EOF", cutAtMs, "0:30"),
        closedCut("ErrUnexpectedEOF", nearAtMs, "0:38"),
        closedCut("io", farAtMs, "1:18"),
      ],
    });
    render(<BandMap lanes={[root]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />);

    // ボタンの箱は中心から 14 + 4 引いた所。1つ目は 60px の真下、2つ目は 76px ではなく 60 + 28 + 4 = 92px に寄せる。
    // 3つ目は 156px で、2つ目と重ならないので真下に置く
    expect([foldBoxX("EOF"), foldBoxX("ErrUnexpectedEOF"), foldBoxX("io")]).toEqual(["42", "74", "138"]);
    // 1つ目の文は次のボタンの手前まで 92 - 14 - 4 - (60 + 14 + 4) = -4px で出さない。2つ目は 156 - 14 - 4 - (92 + 14 + 4) = 28px で
    // 下限の 48px より狭いので出さない。3つ目は次が無いので 64px
    expect([timeWidth("0:30"), timeWidth("0:38"), timeWidth("1:18")]).toEqual(["0", "0", "64"]);
  });

  it("帯の終わり近くで寄せた開き閉じのボタンは、SVG の右端を超えないよう左へ詰める", () => {
    // 8:24 の動画の終わり近くの5つの枝を閉じた場面
    const root = lane({
      id: "root",
      lengthMs: endLengthMs,
      cuts: [
        closedCut("EOF", endFirstMs, "8:16"),
        closedCut("ErrUnexpectedEOF", endSecondMs, "8:20"),
        closedCut("ErrClosedPipe", endFourthMs, "8:21"),
        closedCut("ErrNoProgress", endFifthMs, "8:22"),
        closedCut("ErrShortWrite", endThirdMs, "8:23"),
      ],
    });
    const { container } = render(<BandMap lanes={[root]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />);

    // SVG の幅は、終わりの切り出し点（1006px）の画像の右端 1070px と右の余白 24px で 1094px。終わりのボタンの箱（輪の分を含む 36px）が
    // 1094px に収まるよう中心を 1076px にし、前の4つを 32px ずつ左へ詰める。どのボタンも 28px のまま SVG の中に見える
    expect(container.querySelector("svg")?.getAttribute("width")).toBe("1094");
    expect(
      ["EOF", "ErrUnexpectedEOF", "ErrClosedPipe", "ErrNoProgress", "ErrShortWrite"].map((term) => foldBoxX(term)),
    ).toEqual(["930", "962", "994", "1026", "1058"]);
    // 時刻の文は、次のボタンか右端までに入らないので出さない
    expect(["8:16", "8:20", "8:21", "8:22", "8:23"].map((time) => timeWidth(time))).toEqual(["0", "0", "0", "0", "0"]);
  });

  it("寄せた開き閉じのボタンは、切り出し点から引き出し線を引き、開いた枝の線をボタンの下から出す", () => {
    const openCut = (term: string, atMs: number) => ({ ...closedCut(term, atMs, "0:31"), fold: { ...openFold(term) } });
    const root = lane({
      id: "root",
      lengthMs: 120_000,
      cuts: [closedCut("a", cutAtMs, "0:30"), openCut("b", secondAtMs), openCut("c", thirdAtMs)],
    });
    const branch = (id: string, offsetMs: number) =>
      lane({ id, parentId: "root", depth: 1, offsetMs, lengthMs: 20_000 });
    const { container } = render(
      <BandMap
        lanes={[root, branch("b", secondAtMs), branch("c", thirdAtMs)]}
        onPlay={vi.fn<(laneId: string, atMs: number) => void>()}
      />,
    );

    // 切り出し点は 60・62・64px、ボタンの中心は 60・92・124px。寄せた2つに、輪の中心（帯の中心 95px）からボタンの上端（切り出し点の画像の下端 131px の 4px 下の 135px）へ線を引く
    const leaders = [...container.querySelectorAll("line")].map((line) => lineEnds(line));
    expect(leaders).toEqual(["62,95,92,135", "64,95,124,135"]);
    // 枝の線はボタンの下端（163px）から出す。b はボタンの真下に帯（62〜102px）があるので始まりの画像の上端（197px）へ下ろし、
    // c は帯（64〜104px）の右の外なので帯の中心（9 + 312 + 86 = 407px）まで下ろしてから右端へつなぐ
    const paths = [...container.querySelectorAll("path.stroke-muted-foreground")].map((path) => path.getAttribute("d"));
    expect(paths).toEqual(["M92 163V197", "M124 163V407H104"]);
  });

  it("開き閉じのボタンで Shift+F10 を押すと、その段の「…」の Menu を開く", async () => {
    const user = userEvent.setup();
    render(<BandMap lanes={[foldedRoot(false)]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />);

    screen.getByRole("button", { name: "「EOF」の枝を閉じる" }).focus();
    await user.keyboard("{Shift>}{F10}{/Shift}");
    expect(screen.getByRole("menuitem", { name: "rootの名前を変える" })).not.toBeNull();
  });
});
