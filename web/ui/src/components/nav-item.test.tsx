import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { NavItem } from "@learning-tree/ui/components/nav-item";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";

afterEach(cleanup);

describe("NavItem の現在地", () => {
  it.each([
    {
      name: "現在地は地の色と太字で示す",
      ariaCurrent: "page" as const,
      wantCurrent: "page",
      wantClasses: ["bg-sidebar-accent", "font-bold"],
      notClasses: [],
    },
    {
      name: "現在地でないときは地の色も太字も付けない",
      ariaCurrent: undefined,
      wantCurrent: null,
      wantClasses: [],
      notClasses: ["bg-sidebar-accent", "font-bold"],
    },
  ])("$name", ({ ariaCurrent, wantCurrent, wantClasses, notClasses }) => {
    render(
      <NavItem href="#/projects" icon={<FolderTreeIcon />} aria-current={ariaCurrent}>
        プロジェクト
      </NavItem>,
    );
    const link = screen.getByRole("link", { name: "プロジェクト" });
    expect(link.getAttribute("aria-current")).toBe(wantCurrent);
    for (const name of wantClasses) {
      expect(link.classList).toContain(name);
    }
    for (const name of notClasses) {
      expect(link.classList).not.toContain(name);
    }
  });
});

describe("NavItem の形", () => {
  it("押せる高さと角丸を持ち、ポインターを重ねても下線を引かない", () => {
    render(
      <NavItem href="#/projects" icon={<FolderTreeIcon />}>
        プロジェクト
      </NavItem>,
    );
    const link = screen.getByRole("link", { name: "プロジェクト" });
    for (const name of ["min-h-11", "rounded-md", "no-underline"]) {
      expect(link.classList).toContain(name);
    }
    expect(link.getAttribute("href")).toBe("#/projects");
    expect(link.querySelectorAll("svg")).toHaveLength(1);
  });
});
