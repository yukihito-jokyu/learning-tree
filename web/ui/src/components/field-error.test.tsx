import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { FieldError } from "@learning-tree/ui/components/field-error";

afterEach(cleanup);

describe("FieldError", () => {
  it.each([
    // flow:#109/E5
    { name: "文があるときは印と文を出す", message: "このフォルダには書き込めません。", wantShown: true },
    // flow:#109/E6
    { name: "文が空のときは何も出さない", message: "", wantShown: false },
    { name: "文が空白だけのときも何も出さない", message: " ", wantShown: false },
  ])("$name", ({ message, wantShown }) => {
    const { container } = render(
      <>
        <input aria-label="フォルダ" aria-invalid={wantShown} aria-describedby="folder-error" />
        <FieldError id="folder-error" message={message} />
      </>,
    );
    const error = container.querySelector("#folder-error");
    if (!wantShown) {
      expect(error).toBeNull();
      expect(container.querySelector("svg")).toBeNull();
      return;
    }
    expect(error).not.toBeNull();
    expect(error?.textContent).toBe(message);
    expect(error?.classList).toContain("text-destructive");
    expect(error?.querySelector("svg")).not.toBeNull();
    // 入力欄の aria-describedby から引ける
    const input = screen.getByRole("textbox", { name: "フォルダ" });
    expect(input.getAttribute("aria-describedby")).toBe(error?.id);
  });
});
