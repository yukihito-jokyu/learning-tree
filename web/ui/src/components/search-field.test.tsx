import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { SearchField } from "@learning-tree/ui/components/search-field";

afterEach(cleanup);

describe("SearchField", () => {
  it.each([
    { name: "見えないラベルが入力欄の名前になり、打った文字で onChange を呼ぶ", typed: "線形", wantCalls: 2 },
    { name: "何も打たなければ onChange を呼ばない", typed: "", wantCalls: 0 },
  ])("$name", async ({ typed, wantCalls }) => {
    const user = userEvent.setup();
    const onChange = vi.fn<(event: React.ChangeEvent<HTMLInputElement>) => void>();
    render(<SearchField label="名前で探す" onChange={onChange} />);
    const input = screen.getByRole("searchbox", { name: "名前で探す" });
    expect(screen.getByText("名前で探す").classList).toContain("sr-only");
    await user.tab();
    expect(document.activeElement).toBe(input);
    if (typed !== "") {
      await user.keyboard(typed);
    }
    expect(onChange).toHaveBeenCalledTimes(wantCalls);
  });
});
