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
    // 切り出し点は 30秒を 2px/秒で 60px。帯の下端は 9 + 44 + 14 = 67px で、4px 空けた 71px からボタンを置く（輪の分の 4px を広げる）
    expect([box?.getAttribute("x"), box?.getAttribute("y"), box?.getAttribute("width")]).toEqual(["42", "67", "36"]);
    // 時刻の文はボタンの右端（74px）から 4px 空け、ボタンの上下の真ん中（71 + 14 = 85px）にそろえる
    expect([time?.getAttribute("x"), time?.getAttribute("y")]).toEqual(["78", "75"]);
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

  it("開き閉じのボタンで Shift+F10 を押すと、その段の「…」の Menu を開く", async () => {
    const user = userEvent.setup();
    render(<BandMap lanes={[foldedRoot(false)]} onPlay={vi.fn<(laneId: string, atMs: number) => void>()} />);

    screen.getByRole("button", { name: "「EOF」の枝を閉じる" }).focus();
    await user.keyboard("{Shift>}{F10}{/Shift}");
    expect(screen.getByRole("menuitem", { name: "rootの名前を変える" })).not.toBeNull();
  });
});
