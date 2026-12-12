import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Switch } from "@learning-tree/ui/components/switch";

afterEach(cleanup);

describe("Switch", () => {
  it.each([
    { name: "オンなら押された状態で読ませる", checked: true },
    { name: "オフなら押されていない状態で読ませる", checked: false },
  ])("$name", ({ checked }) => {
    render(
      <Switch
        label="できたら知らせる"
        description="作成が終わったときと、失敗したとき"
        checked={checked}
        onCheckedChange={vi.fn<(checked: boolean) => void>()}
      />,
    );
    const input = screen.getByRole<HTMLInputElement>("switch", { name: "できたら知らせる" });
    expect(input.checked).toBe(checked);
    expect(input.getAttribute("aria-describedby")).not.toBeNull();
    expect(screen.getByText("作成が終わったときと、失敗したとき").id).toBe(input.getAttribute("aria-describedby"));
  });

  it.each([
    { name: "オフの行を押すと true で呼ぶ", checked: false, want: true },
    { name: "オンの行を押すと false で呼ぶ", checked: true, want: false },
  ])("$name", async ({ checked, want }) => {
    const onCheckedChange = vi.fn<(checked: boolean) => void>();
    render(<Switch label="できたら知らせる" checked={checked} onCheckedChange={onCheckedChange} />);
    await userEvent.click(screen.getByText("できたら知らせる"));
    expect(onCheckedChange).toHaveBeenCalledExactlyOnceWith(want);
  });

  it("disabled なら押しても呼ばない", async () => {
    const onCheckedChange = vi.fn<(checked: boolean) => void>();
    render(<Switch label="できたら知らせる" checked={false} disabled onCheckedChange={onCheckedChange} />);
    await userEvent.click(screen.getByRole("switch", { name: "できたら知らせる" }));
    expect(onCheckedChange).not.toHaveBeenCalled();
  });
});
