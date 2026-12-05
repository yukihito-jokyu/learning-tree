import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { TextField } from "@learning-tree/ui/components/text-field";

afterEach(cleanup);

describe("TextField の誤り", () => {
  it.each([
    { name: "誤りが無ければ、枠を誤りの色にせず、文も出さない", error: undefined, wantInvalid: false },
    { name: "誤りが空なら、誤りが無いものとして扱う", error: " ", wantInvalid: false },
    {
      name: "誤りがあれば、枠を誤りの色にし、下に文を出して入力欄と結ぶ",
      error: "名前を入れてください。",
      wantInvalid: true,
    },
  ])("$name", ({ error, wantInvalid }) => {
    render(<TextField id="project-name" label="名前" error={error} />);
    const input = screen.getByRole("textbox", { name: "名前" });
    expect(input.getAttribute("aria-invalid")).toBe(wantInvalid ? "true" : null);
    expect(input.classList.contains("border-destructive")).toBe(wantInvalid);
    const describedBy = input.getAttribute("aria-describedby");
    if (!wantInvalid) {
      expect(describedBy).toBeNull();
      return;
    }
    expect(describedBy).toBe("project-name-error");
    expect(document.querySelector("#project-name-error")?.textContent).toBe(error);
  });
});

describe("TextField の入力", () => {
  it("名前を押すと入力欄に移り、打った文で onChange を呼ぶ", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn<(value: string) => void>();
    render(
      <TextField
        label="名前"
        onChange={(event) => {
          onChange(event.target.value);
        }}
      />,
    );
    await user.click(screen.getByText("名前"));
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "名前" }));
    await user.keyboard("線");
    expect(onChange).toHaveBeenCalledWith("線");
  });
});
