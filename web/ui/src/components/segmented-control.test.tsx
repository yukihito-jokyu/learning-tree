import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { SegmentedControl } from "@learning-tree/ui/components/segmented-control";

afterEach(cleanup);

const options = [
  { value: "opened", label: "最近開いた順" },
  { value: "name", label: "名前順" },
  { value: "created", label: "作った順" },
] as const;

type Sort = (typeof options)[number]["value"];

describe("SegmentedControl の選択", () => {
  it.each([
    {
      name: "value の選択肢だけが選ばれ、太字と bg-card で示し、高さは押せるものの最小の 44px にする",
      value: "opened" as const,
      want: "最近開いた順",
    },
    { name: "value を変えると、選ばれている選択肢も変わる", value: "name" as const, want: "名前順" },
  ])("$name", ({ value, want }) => {
    render(
      <SegmentedControl
        legend="並び順"
        name="sort"
        options={options}
        value={value}
        onValueChange={vi.fn<(value: Sort) => void>()}
      />,
    );
    expect(screen.getByRole("radiogroup", { name: "並び順" })).toBeTruthy();
    const checked = screen.getAllByRole<HTMLInputElement>("radio").filter((radio) => radio.checked);
    expect(checked.map((radio) => radio.labels?.[0]?.textContent)).toEqual([want]);
    for (const name of ["has-checked:bg-card", "has-checked:font-bold", "text-muted-foreground", "min-h-11"]) {
      expect(screen.getByText(want).classList).toContain(name);
    }
  });
});

describe("SegmentedControl の操作", () => {
  it.each([
    {
      name: "選択肢の文を押すと、その値で onValueChange を1回呼ぶ",
      act: async (user: ReturnType<typeof userEvent.setup>) => {
        await user.click(screen.getByText("作った順"));
      },
      want: "created",
    },
    {
      name: "Tab で選ばれている選択肢に止まり、右の矢印で次の値を選ぶ",
      act: async (user: ReturnType<typeof userEvent.setup>) => {
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("radio", { name: "最近開いた順" }));
        await user.keyboard("{ArrowRight}");
      },
      want: "name",
    },
  ])("$name", async ({ act, want }) => {
    const user = userEvent.setup();
    const onValueChange = vi.fn<(value: Sort) => void>();
    render(
      <SegmentedControl legend="並び順" name="sort" options={options} value="opened" onValueChange={onValueChange} />,
    );
    await act(user);
    expect(onValueChange).toHaveBeenCalledTimes(1);
    expect(onValueChange).toHaveBeenCalledWith(want);
  });
});
