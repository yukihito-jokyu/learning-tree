import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createRef } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { MenuHandle } from "@learning-tree/ui/components/menu";
import { Menu, MenuHandleContext, MenuItem, MenuLink, MenuSeparator } from "@learning-tree/ui/components/menu";
import { EllipsisIcon } from "@learning-tree/ui/icons/ellipsis";
import { PencilIcon } from "@learning-tree/ui/icons/pencil";
import { Trash2Icon } from "@learning-tree/ui/icons/trash-2";

afterEach(cleanup);

// WebKit（Safari・macOS の WKWebView）で button を押す形。押した button にフォーカスを移さないので、
// mousedown の既定の動きが止められていなければ、今のフォーカスが外れるだけになる（先に blur、次に click）
function clickLikeWebKit(button: HTMLElement): Promise<void> {
  if (fireEvent.mouseDown(button)) {
    const focused = document.activeElement;
    if (focused instanceof HTMLElement) {
      act(() => {
        focused.blur();
      });
    }
  }
  fireEvent.mouseUp(button);
  fireEvent.click(button);
  return Promise.resolve();
}

// 項目の数（名前と説明を直す・削除する）
const itemCount = 2;

function renderMenu(onDelete = vi.fn<() => void>()) {
  render(
    <>
      <Menu label="Goのメニュー" icon={<EllipsisIcon />}>
        <MenuLink href="#/projects/go/edit" icon={<PencilIcon />}>
          名前と説明を直す
        </MenuLink>
        <MenuSeparator />
        <MenuItem destructive icon={<Trash2Icon />} onClick={onDelete}>
          削除する
        </MenuItem>
      </Menu>
      <button type="button">外のボタン</button>
    </>,
  );
  return { trigger: screen.getByRole("button", { name: "Goのメニュー" }), onDelete };
}

// 開いている間に描き直すため、1つ目の項目の文を props で替えられる Menu
function Labeled({ suffix }: { suffix: string }) {
  return (
    <Menu label="Goのメニュー" icon={<EllipsisIcon />}>
      <MenuItem icon={<PencilIcon />}>{`名前と説明を直す${suffix}`}</MenuItem>
      <MenuItem destructive icon={<Trash2Icon />}>
        削除する
      </MenuItem>
    </Menu>
  );
}

describe("Menu の開き方", () => {
  it.each([
    { name: "Enter で開くと最初の項目へ移る", keys: "{Enter}", wantFocus: "名前と説明を直す" },
    { name: "下の矢印で開くと最初の項目へ移る", keys: "{ArrowDown}", wantFocus: "名前と説明を直す" },
    { name: "上の矢印で開くと最後の項目へ移る", keys: "{ArrowUp}", wantFocus: "削除する" },
  ])("$name", async ({ keys, wantFocus }) => {
    const user = userEvent.setup();
    const { trigger } = renderMenu();
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByRole("menu")).toBeNull();

    trigger.focus();
    await user.keyboard(keys);

    expect(trigger.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("menu", { name: "Goのメニュー" })).not.toBeNull();
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: wantFocus }));
  });
});

describe("Menu の中の動き", () => {
  it.each([
    { name: "下の矢印で次の項目へ移る", keys: "{ArrowDown}", wantFocus: "削除する" },
    { name: "最初の項目で上の矢印を押すと最後へ回る", keys: "{ArrowUp}", wantFocus: "削除する" },
    { name: "最後の項目から下の矢印で最初へ回る", keys: "{ArrowDown}{ArrowDown}", wantFocus: "名前と説明を直す" },
    { name: "End で最後へ移る", keys: "{End}", wantFocus: "削除する" },
    { name: "Home で最初へ移る", keys: "{End}{Home}", wantFocus: "名前と説明を直す" },
  ])("$name", async ({ keys, wantFocus }) => {
    const user = userEvent.setup();
    const { trigger } = renderMenu();
    trigger.focus();
    await user.keyboard("{Enter}");

    await user.keyboard(keys);

    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: wantFocus }));
  });

  it("開いている間に描き直しても、移った項目のフォーカスを最初の項目へ戻さない", async () => {
    const user = userEvent.setup();
    const { rerender } = render(<Labeled suffix="" />);
    screen.getByRole("button", { name: "Goのメニュー" }).focus();
    await user.keyboard("{Enter}{ArrowDown}");

    rerender(<Labeled suffix="（描き直し）" />);

    expect(screen.getByRole("menuitem", { name: "名前と説明を直す（描き直し）" })).not.toBeNull();
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "削除する" }));
  });
});

describe("Menu の閉じ方", () => {
  it.each([
    { name: "Esc で閉じて開くボタンへ戻る", keys: "{Escape}", wantTriggerFocused: true },
    { name: "Tab で外へ出ると閉じる", keys: "{Tab}", wantTriggerFocused: false },
    { name: "Shift+Tab で開くボタンへ戻ると閉じる", keys: "{Shift>}{Tab}{/Shift}", wantTriggerFocused: true },
  ])("$name", async ({ keys, wantTriggerFocused }) => {
    const user = userEvent.setup();
    const { trigger } = renderMenu();
    trigger.focus();
    await user.keyboard("{Enter}");

    await user.keyboard(keys);

    expect(screen.queryByRole("menu")).toBeNull();
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    expect(document.activeElement === trigger).toBe(wantTriggerFocused);
  });

  it.each([
    {
      name: "開いている間に開くボタンを押すと閉じる（Chrome の形）",
      click: async (button: HTMLElement) => {
        await userEvent.setup().click(button);
      },
    },
    { name: "開いている間に開くボタンを押すと閉じる（WebKit の形）", click: clickLikeWebKit },
  ])("$name", async ({ click }) => {
    const { trigger } = renderMenu();
    await click(trigger);
    expect(screen.queryByRole("menu")).not.toBeNull();

    await click(trigger);

    expect(screen.queryByRole("menu")).toBeNull();
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    expect(document.activeElement).toBe(trigger);
  });

  it("ほかの場所を押すと閉じる", async () => {
    const user = userEvent.setup();
    const { trigger } = renderMenu();
    await user.click(trigger);

    await user.click(screen.getByRole("button", { name: "外のボタン" }));

    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("項目を選ぶと、開くボタンへ戻ってから項目の操作が続く", async () => {
    const user = userEvent.setup();
    let focusedOnSelect: Element | null = null;
    const { trigger, onDelete } = renderMenu(
      vi.fn<() => void>(() => {
        focusedOnSelect = document.activeElement;
      }),
    );
    trigger.focus();
    await user.keyboard("{ArrowUp}{Enter}");

    expect(onDelete).toHaveBeenCalledTimes(1);
    expect(focusedOnSelect).toBe(trigger);
    expect(screen.queryByRole("menu")).toBeNull();
  });
});

describe("Menu の項目の選び方", () => {
  it("MenuLink を選ぶと、閉じて開くボタンへ戻り、リンクの先へ移る", async () => {
    const user = userEvent.setup();
    globalThis.location.hash = "";
    const { trigger } = renderMenu();
    trigger.focus();
    await user.keyboard("{Enter}{Enter}");

    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(trigger);
    expect(globalThis.location.hash).toBe("#/projects/go/edit");
  });
});

describe("2つの Menu", () => {
  it("A を開いたまま B を押すと、A が閉じて B だけが開く", async () => {
    const user = userEvent.setup();
    render(
      <>
        <Menu label="Aのメニュー" icon={<EllipsisIcon />}>
          <MenuItem icon={<PencilIcon />}>Aの項目</MenuItem>
        </Menu>
        <Menu label="Bのメニュー" icon={<EllipsisIcon />}>
          <MenuItem icon={<PencilIcon />}>Bの項目</MenuItem>
        </Menu>
      </>,
    );
    await user.click(screen.getByRole("button", { name: "Aのメニュー" }));

    await user.click(screen.getByRole("button", { name: "Bのメニュー" }));

    expect(screen.getAllByRole("menu").map((menu) => menu.getAttribute("aria-label"))).toEqual(["Bのメニュー"]);
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "Bの項目" }));
  });
});

describe("Menu の形", () => {
  it("一覧は晴天の Menu の見た目で、危ない操作は太字の取り消しの色にする", async () => {
    const user = userEvent.setup();
    const { trigger } = renderMenu();
    await user.click(trigger);

    const menu = screen.getByRole("menu");
    for (const name of ["bg-popover", "border-border", "rounded-lg", "z-20"]) {
      expect(menu.classList).toContain(name);
    }
    const items = screen.getAllByRole("menuitem");
    expect(items).toHaveLength(itemCount);
    for (const item of items) {
      expect(item.classList).toContain("min-h-11");
      expect(item.querySelectorAll("svg")).toHaveLength(1);
    }
    const destructive = screen.getByRole("menuitem", { name: "削除する" });
    expect(destructive.classList).toContain("text-destructive");
    expect(destructive.classList).toContain("font-bold");
    expect(screen.getByRole("separator")).not.toBeNull();
  });
});

describe("Menu の一覧の向き", () => {
  it.each([
    { align: undefined, want: "300px" },
    { align: "end" as const, want: "300px" },
    { align: "start" as const, want: "256px" },
  ])("align が $align なら一覧を開くボタンの下に置き、そろえる端を $want にする", async ({ align, want }) => {
    const user = userEvent.setup();
    render(
      <Menu label="Goのメニュー" icon={<EllipsisIcon />} align={align}>
        <MenuItem icon={<PencilIcon />}>名前を変える</MenuItem>
      </Menu>,
    );
    const trigger = screen.getByRole("button", { name: "Goのメニュー" });
    // 開くボタンは左 256px・右 300px・下 64px。jsdom は一覧の幅を 0 にするので、end の左は開くボタンの右になる
    trigger.getBoundingClientRect = () => DOMRect.fromRect({ x: 256, y: 20, width: 44, height: 44 });
    await user.click(trigger);
    const menu = screen.getByRole("menu");
    expect(menu.style.left).toBe(want);
    expect(menu.style.top).toBe("64px");
  });

  it.each([
    { event: "scroll", name: "画面を送る" },
    { event: "resize", name: "窓の大きさが変わる" },
  ])("開いている間に$nameと閉じ、フォーカスを開くボタンへ戻す", async ({ event }) => {
    const user = userEvent.setup();
    render(
      <Menu label="Goのメニュー" icon={<EllipsisIcon />}>
        <MenuItem icon={<PencilIcon />}>名前を変える</MenuItem>
      </Menu>,
    );
    const trigger = screen.getByRole("button", { name: "Goのメニュー" });
    await user.click(trigger);
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "名前を変える" }));
    act(() => {
      globalThis.dispatchEvent(new Event(event));
    });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(trigger);
  });
});

// 外の「開いた所」にフォーカスを置き、MenuHandleContext で受け取った MenuHandle で開く
function renderOpener(onRename = vi.fn<() => void>()) {
  const handle = createRef<MenuHandle>();
  render(
    <>
      <button type="button">開いた所</button>
      <MenuHandleContext value={handle}>
        <Menu label="Goのメニュー" icon={<EllipsisIcon />}>
          <MenuItem icon={<PencilIcon />} onClick={onRename}>
            名前を変える
          </MenuItem>
        </Menu>
      </MenuHandleContext>
    </>,
  );
  const from = screen.getByRole("button", { name: "開いた所" });
  from.focus();
  act(() => {
    handle.current?.open(from);
  });
  return { from, onRename };
}

describe("Menu を外から開く", () => {
  it("MenuHandleContext の open で開くと最初の項目へ移る", () => {
    renderOpener();
    expect(screen.getByRole("button", { name: "Goのメニュー" }).getAttribute("aria-expanded")).toBe("true");
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "名前を変える" }));
  });

  it("画面を送って閉じると、開いた所へフォーカスを戻す", () => {
    const { from } = renderOpener();
    act(() => {
      globalThis.dispatchEvent(new Event("scroll"));
    });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(from);
  });

  it.each([
    { name: "Esc", keys: "{Escape}" },
    { name: "項目を選ぶ", keys: "{Enter}" },
  ])("$name で閉じると、開くボタンではなく開いた所へ戻る", async ({ keys }) => {
    const user = userEvent.setup();
    const { from } = renderOpener();
    await user.keyboard(keys);
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(from);
  });

  it("外から開いて閉じた後に開くボタンで開くと、閉じたら開くボタンへ戻る", async () => {
    const user = userEvent.setup();
    renderOpener();
    await user.keyboard("{Escape}");
    const trigger = screen.getByRole("button", { name: "Goのメニュー" });
    await user.click(trigger);
    await user.keyboard("{Escape}");
    expect(document.activeElement).toBe(trigger);
  });
});
