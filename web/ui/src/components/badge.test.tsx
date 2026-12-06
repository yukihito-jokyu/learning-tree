import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Badge } from "@learning-tree/ui/components/badge";

afterEach(cleanup);

describe("Badge", () => {
  it.each([
    { name: "種類を渡さなければ通常", kind: undefined, wantClasses: ["bg-muted", "text-link"] },
    { name: "完了", kind: "success" as const, wantClasses: ["bg-success-soft", "text-success"] },
    { name: "注意", kind: "warning" as const, wantClasses: ["bg-warning-soft", "text-warning"] },
    { name: "要対応", kind: "destructive" as const, wantClasses: ["bg-destructive-soft", "text-destructive"] },
  ])("$name", ({ kind, wantClasses }) => {
    render(<Badge kind={kind}>下書き</Badge>);
    const badge = screen.getByText("下書き");
    expect(badge.tagName).toBe("SPAN");
    for (const name of [...wantClasses, "h-6", "rounded-[6px]", "text-xs", "font-bold"]) {
      expect(badge.classList).toContain(name);
    }
  });
});
