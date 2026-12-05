import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Radio } from "@learning-tree/ui/components/radio";

afterEach(cleanup);

const options = [
  { value: "system", label: "端末に合わせる" },
  { value: "light", label: "明" },
  { value: "dark", label: "暗" },
] as const;

describe("Radio の選択", () => {
  it.each([
    { name: "value の選択肢だけが選ばれている", value: "light", wantChecked: "明" },
    { name: "value を変えると、選ばれている選択肢も変わる", value: "dark", wantChecked: "暗" },
  ])("$name", ({ value, wantChecked }) => {
    render(
      <Radio
        legend="表示"
        name="theme"
        options={options}
        value={value}
        onValueChange={vi.fn<(value: string) => void>()}
      />,
    );
    expect(screen.getByRole("radiogroup", { name: "表示" })).toBeTruthy();
    const radios = screen.getAllByRole<HTMLInputElement>("radio");
    expect(radios).toHaveLength(options.length);
    expect(radios.filter((radio) => radio.checked).map((radio) => radio.labels?.[0]?.textContent)).toEqual([
      wantChecked,
    ]);
  });
});

describe("Radio の操作", () => {
  it.each([
    {
      name: "選択肢の文を押すと、その値で onValueChange を1回呼ぶ",
      act: async (user: ReturnType<typeof userEvent.setup>) => {
        await user.click(screen.getByText("暗"));
      },
      want: "dark",
    },
    {
      name: "Tab で選ばれている選択肢に止まり、下の矢印で次の値を選ぶ",
      act: async (user: ReturnType<typeof userEvent.setup>) => {
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("radio", { name: "端末に合わせる" }));
        await user.keyboard("{ArrowDown}");
      },
      want: "light",
    },
  ])("$name", async ({ act, want }) => {
    const user = userEvent.setup();
    const onValueChange = vi.fn<(value: string) => void>();
    render(<Radio legend="表示" name="theme" options={options} value="system" onValueChange={onValueChange} />);
    await act(user);
    expect(onValueChange).toHaveBeenCalledTimes(1);
    expect(onValueChange).toHaveBeenCalledWith(want);
  });

  it("押せないときは選択肢を押しても onValueChange を呼ばない", async () => {
    const user = userEvent.setup();
    const onValueChange = vi.fn<(value: string) => void>();
    render(
      <Radio legend="表示" name="theme" options={options} value="system" onValueChange={onValueChange} disabled />,
    );
    await user.click(screen.getByText("暗"));
    expect(onValueChange).not.toHaveBeenCalled();
    for (const radio of screen.getAllByRole<HTMLInputElement>("radio")) {
      expect(radio.matches(":disabled")).toBe(true);
    }
  });
});

describe("Radio の形", () => {
  it("行は押せる高さを持ち、丸い印は選ぶと地を primary にする", () => {
    render(
      <Radio
        legend="表示"
        name="theme"
        options={options}
        value="system"
        onValueChange={vi.fn<(value: string) => void>()}
      />,
    );
    const radio = screen.getByRole("radio", { name: "端末に合わせる" });
    for (const name of ["rounded-full", "border-input", "checked:bg-primary"]) {
      expect(radio.classList).toContain(name);
    }
    expect(radio.closest("label")?.classList).toContain("min-h-11");
  });
});
