import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { ListRow } from "@learning-tree/ui/components/list-row";
import { FolderTreeIcon } from "@learning-tree/ui/icons/folder-tree";

afterEach(cleanup);

// 行の中の印は、左のアイコンと右端の chev の2つ
const iconCount = 2;

describe("ListRow", () => {
  it.each([
    { name: "補足があれば項目名の下に出す", description: "行列と固有値", wantTexts: ["線形代数", "行列と固有値"] },
    { name: "補足が空なら項目名だけを出す", description: "", wantTexts: ["線形代数"] },
    { name: "補足が無ければ項目名だけを出す", description: undefined, wantTexts: ["線形代数"] },
  ])("$name", ({ description, wantTexts }) => {
    render(<ListRow href="#/projects/1" icon={<FolderTreeIcon />} label="線形代数" description={description} />);
    const link = screen.getByRole("link");
    expect(link.getAttribute("href")).toBe("#/projects/1");
    const texts = [...link.querySelectorAll("span.truncate")].map((el) => el.textContent);
    expect(texts).toEqual(wantTexts);
    for (const name of ["min-h-14", "border-t", "border-border", "hover:bg-accent"]) {
      expect(link.classList).toContain(name);
    }
    expect(link.querySelectorAll("svg")).toHaveLength(iconCount);
  });
});

describe("ListRow の省ける印と状態", () => {
  it("icon が無ければ左の印を出さず、aside があれば chev の前に出す", () => {
    render(<ListRow href="#/v/1" label="io.Readerとは" aside={<span data-testid="aside">作成中</span>} />);
    const link = screen.getByRole("link");
    // 右端の chev だけ
    expect(link.querySelectorAll("svg")).toHaveLength(1);
    const aside = screen.getByTestId("aside");
    expect(aside.nextElementSibling?.tagName.toLowerCase()).toBe("svg");
  });
});
