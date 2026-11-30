import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Banner } from "@learning-tree/ui/components/banner";

afterEach(cleanup);

describe("Banner", () => {
  it.each([
    // flow:#109/E7
    { name: "要対応", kind: "destructive" as const, wantBg: "bg-destructive-soft", wantMark: "text-destructive" },
    // flow:#109/E8
    { name: "完了", kind: "success" as const, wantBg: "bg-success-soft", wantMark: "text-success" },
    // flow:#109/E8
    { name: "注意", kind: "warning" as const, wantBg: "bg-warning-soft", wantMark: "text-warning" },
  ])("$name", ({ kind, wantBg, wantMark }) => {
    render(<Banner kind={kind} title="保存できませんでした。" description="もう一度お試しください。" />);
    const banner = screen.getByRole("alert");
    expect(banner.classList).toContain(wantBg);
    expect(banner.classList).toContain("text-foreground");
    expect([...banner.classList].some((name) => name.startsWith("border-l"))).toBe(false);
    const mark = banner.querySelector("svg");
    expect(mark?.getAttribute("class")).toContain(wantMark);
    expect(screen.getByText("保存できませんでした。").classList).toContain("font-bold");
    expect(screen.getByText("もう一度お試しください。").classList).not.toContain("font-bold");
  });

  // flow:#109/E8
  it("印の形が種類ごとに違う", () => {
    const kinds = ["destructive", "success", "warning"] as const;
    const shapes = kinds.map((kind) => {
      const { container, unmount } = render(<Banner kind={kind} title="要点" description="次にすること" />);
      const shape = container.querySelector("svg")?.innerHTML ?? "";
      unmount();
      return shape;
    });
    expect(new Set(shapes).size).toBe(kinds.length);
  });
});
