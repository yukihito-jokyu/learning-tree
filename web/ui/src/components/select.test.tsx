import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Select } from "@learning-tree/ui/components/select";

afterEach(cleanup);

describe("Select の誤り", () => {
  it.each([
    { name: "誤りが無ければ、枠を誤りの色にせず、文も出さない", error: undefined, wantInvalid: false },
    { name: "誤りが空なら、誤りが無いものとして扱う", error: " ", wantInvalid: false },
    {
      name: "誤りがあれば、枠を誤りの色にし、下に文を出して選ぶ欄と結ぶ",
      error: "選べないテンプレートです。",
      wantInvalid: true,
    },
  ])("$name", ({ error, wantInvalid }) => {
    render(
      <Select id="template" label="テンプレート" error={error}>
        <option value="">選ばない</option>
      </Select>,
    );
    const select = screen.getByRole("combobox", { name: "テンプレート" });
    expect(select.getAttribute("aria-invalid")).toBe(wantInvalid ? "true" : null);
    expect(select.classList.contains("border-destructive")).toBe(wantInvalid);
    const describedBy = select.getAttribute("aria-describedby");
    if (!wantInvalid) {
      expect(describedBy).toBeNull();
      return;
    }
    expect(describedBy).toBe("template-error");
    expect(document.querySelector("#template-error")?.textContent).toBe(error);
  });
});

describe("Select の選択", () => {
  it("名前を押すと選ぶ欄に移り、キーボードで選んだ値で onChange を呼ぶ", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn<(value: string) => void>();
    render(
      <Select
        label="テンプレート"
        defaultValue=""
        onChange={(event) => {
          onChange(event.target.value);
        }}
      >
        <option value="">選ばない</option>
        <option value="a">用語を1本で解説</option>
      </Select>,
    );
    await user.click(screen.getByText("テンプレート"));
    const select = screen.getByRole("combobox", { name: "テンプレート" });
    expect(document.activeElement).toBe(select);
    await user.selectOptions(select, "a");
    expect(onChange).toHaveBeenCalledWith("a");
  });
});
