import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Header } from "@learning-tree/ui/components/header";

afterEach(cleanup);

describe("Header", () => {
  it("左に戻る、中央に画面名を置き、戻るを押すと onBack を呼ぶ", () => {
    const onBack = vi.fn<() => void>();
    render(<Header title="Go標準パッケージ" backLabel="「プロジェクト」に戻る" onBack={onBack} />);
    const header = screen.getByRole("banner");
    for (const name of ["sticky", "top-0", "z-10", "h-13", "bg-card", "border-b", "border-border"]) {
      expect(header.classList).toContain(name);
    }
    expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Go標準パッケージ");
    const back = screen.getByRole("button", { name: "「プロジェクト」に戻る" });
    // 押せる大きさは 44px
    expect(back.classList).toContain("size-11");
    fireEvent.click(back);
    expect(onBack).toHaveBeenCalledTimes(1);
  });
});
