import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { TextArea } from "@learning-tree/ui/components/text-area";

afterEach(cleanup);

describe("TextArea の誤り", () => {
  it.each([
    { name: "誤りが無ければ、枠を誤りの色にせず、文も出さない", error: undefined, wantInvalid: false },
    { name: "誤りが空なら、誤りが無いものとして扱う", error: " ", wantInvalid: false },
    {
      name: "誤りがあれば、枠を誤りの色にし、下に文を出して入力欄と結ぶ",
      error: "指示文を入れてください。",
      wantInvalid: true,
    },
  ])("$name", ({ error, wantInvalid }) => {
    render(<TextArea id="template-body" label="指示文" error={error} />);
    const input = screen.getByRole("textbox", { name: "指示文" });
    expect(input.getAttribute("aria-invalid")).toBe(wantInvalid ? "true" : null);
    expect(input.classList.contains("border-destructive")).toBe(wantInvalid);
    const describedBy = input.getAttribute("aria-describedby");
    if (!wantInvalid) {
      expect(describedBy).toBeNull();
      return;
    }
    expect(describedBy).toBe("template-body-error");
    expect(document.querySelector("#template-body-error")?.textContent).toBe(error);
  });
});

describe("TextArea の入力", () => {
  it("名前を押すと入力欄に移り、打った文で onChange を呼ぶ", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn<(value: string) => void>();
    render(
      <TextArea
        label="指示文"
        onChange={(event) => {
          onChange(event.target.value);
        }}
      />,
    );
    await user.click(screen.getByText("指示文"));
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "指示文" }));
    await user.keyboard("線");
    expect(onChange).toHaveBeenCalledWith("線");
  });
});

describe("TextArea のラベルの補足", () => {
  it.each([
    { name: "補足が無ければ、ラベルだけを出す", labelAside: undefined, wantAside: null },
    {
      name: "補足があれば、ラベルと同じ行に弱い色で出す",
      labelAside: "差し込む位置：文の最後",
      wantAside: "差し込む位置：文の最後",
    },
  ])("$name", ({ labelAside, wantAside }) => {
    render(<TextArea label="指示文" labelAside={labelAside} />);
    const label = screen.getByText("指示文");
    const aside = label.nextElementSibling;
    expect(aside?.textContent ?? null).toBe(wantAside);
    if (wantAside !== null) {
      expect(aside?.classList).toContain("text-muted-foreground");
    }
    expect(screen.getByRole("textbox", { name: "指示文" })).toBeTruthy();
  });
});
