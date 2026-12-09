import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { TabBar, TabBarItem } from "@learning-tree/ui/components/tab-bar";
import { FolderIcon } from "@learning-tree/ui/icons/folder";

afterEach(cleanup);

describe("TabBar", () => {
  it.each([
    {
      name: "現在地はアイコンと文字を text-link と太字で示す",
      ariaCurrent: "page" as const,
      wantCurrent: "page",
      wantClasses: ["text-link", "font-bold"],
      notClasses: ["text-muted-foreground"],
    },
    {
      name: "現在地でないときは text-muted-foreground",
      ariaCurrent: undefined,
      wantCurrent: null,
      wantClasses: ["text-muted-foreground"],
      notClasses: ["text-link", "font-bold"],
    },
  ])("$name", ({ ariaCurrent, wantCurrent, wantClasses, notClasses }) => {
    render(
      <TabBar aria-label="タブ">
        <TabBarItem href="#/projects" icon={<FolderIcon />} aria-current={ariaCurrent}>
          プロジェクト
        </TabBarItem>
      </TabBar>,
    );
    const nav = screen.getByRole("navigation", { name: "タブ" });
    for (const name of ["bg-card", "border-t", "border-border", "z-10"]) {
      expect(nav.classList).toContain(name);
    }
    const link = screen.getByRole("link", { name: "プロジェクト" });
    expect(link.getAttribute("aria-current")).toBe(wantCurrent);
    expect(link.getAttribute("href")).toBe("#/projects");
    // 押せる大きさ（44px 以上）と、タブバーだけの文字の大きさ
    for (const name of ["min-h-14", "min-w-11", "text-micro", ...wantClasses]) {
      expect(link.classList).toContain(name);
    }
    for (const name of notClasses) {
      expect(link.classList).not.toContain(name);
    }
  });
});
