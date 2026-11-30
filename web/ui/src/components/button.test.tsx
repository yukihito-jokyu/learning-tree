import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Button } from "@learning-tree/ui/components/button";

afterEach(cleanup);

describe("Button の種類", () => {
  it.each([
    {
      // flow:#109/E1
      name: "主（種類を指定しない）",
      variant: undefined,
      want: [
        "h-12",
        "text-button",
        "rounded-md",
        "shadow-press",
        "active:translate-y-0.75",
        "active:shadow-none",
        "duration-120",
      ],
    },
    {
      // flow:#109/E2
      name: "控えめ",
      variant: "outline" as const,
      want: ["bg-secondary", "border-border", "hover:bg-accent"],
    },
    {
      // flow:#109/E3
      name: "取り消し",
      variant: "destructive" as const,
      want: ["text-destructive-foreground"],
    },
  ])("$name", ({ variant, want }) => {
    render(<Button variant={variant}>保存して始める</Button>);
    const button = screen.getByRole("button", { name: "保存して始める" });
    for (const name of want) {
      expect(button.classList).toContain(name);
    }
    expect(button.classList).not.toContain("rounded-full");
  });
});

describe("Button の待ち", () => {
  it.each([
    // flow:#109/E4
    { name: "待ちのときは回転の印が出て押せない", pending: true, wantDisabled: true, wantCalls: 0, wantSpinner: 1 },
    { name: "待ちでないときは押せる", pending: false, wantDisabled: false, wantCalls: 1, wantSpinner: 0 },
  ])("$name", ({ pending, wantDisabled, wantCalls, wantSpinner }) => {
    const onClick = vi.fn<() => void>();
    render(
      <Button pending={pending} onClick={onClick}>
        保存して始める
      </Button>,
    );
    const button = screen.getByRole("button", { name: "保存して始める" });
    fireEvent.click(button);
    expect(button.hasAttribute("disabled")).toBe(wantDisabled);
    expect(button.getAttribute("aria-busy")).toBe(pending ? "true" : null);
    expect(onClick).toHaveBeenCalledTimes(wantCalls);
    expect(button.querySelectorAll("svg.animate-spin")).toHaveLength(wantSpinner);
  });
});

describe("Button の種類の既定", () => {
  it("種類に null を渡しても主になる", () => {
    render(<Button variant={null}>保存して始める</Button>);
    const button = screen.getByRole("button", { name: "保存して始める" });
    expect(button.classList).toContain("bg-primary");
    expect(button.dataset.variant).toBe("default");
  });
});

describe("Button の asChild", () => {
  it.each([
    { name: "押せないときは子の要素も押せない見た目と aria-disabled になる", disabled: true, wantBlocked: true },
    { name: "押せるときは子の要素をそのまま出す", disabled: false, wantBlocked: false },
  ])("$name", ({ disabled, wantBlocked }) => {
    render(
      <Button asChild disabled={disabled}>
        <a href="#next">次へ</a>
      </Button>,
    );
    const link = screen.getByRole("link", { name: "次へ" });
    expect(link.getAttribute("aria-disabled")).toBe(wantBlocked ? "true" : null);
    expect(link.classList.contains("pointer-events-none")).toBe(wantBlocked);
  });
});
