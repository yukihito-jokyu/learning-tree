import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ErrorState } from "@learning-tree/ui/components/error-state";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";

afterEach(cleanup);

describe("ErrorState", () => {
  // flow:#109/E11
  it("印・題・説明・もう一度読み込むのボタンを出し、押すと onRetry を1回呼ぶ", () => {
    const onRetry = vi.fn<() => void>();
    render(
      <ErrorState
        icon={<CircleAlertIcon />}
        title="設定を読めませんでした。"
        description="もう一度読み込んでください。"
        onRetry={onRetry}
      />,
    );
    const alert = screen.getByRole("alert");
    const iconBase = alert.querySelector("svg")?.parentElement;
    for (const name of ["rounded-xl", "bg-destructive-soft", "text-destructive"]) {
      expect(iconBase?.classList).toContain(name);
    }
    expect(screen.getByText("設定を読めませんでした。")).toBeTruthy();
    expect(screen.getByText("もう一度読み込んでください。")).toBeTruthy();
    const button = screen.getByRole("button", { name: "もう一度読み込む" });
    // Enter で押せるのは、ブラウザが標準の button 要素に持たせる働き。jsdom は Enter から click を起こさないので、
    // 標準の button 要素で、フォーカスを受けられることを確かめてから押す
    expect(button.tagName).toBe("BUTTON");
    expect(button.getAttribute("type")).toBe("button");
    button.focus();
    expect(document.activeElement).toBe(button);
    fireEvent.click(button);
    expect(onRetry).toHaveBeenCalledTimes(1);
  });
});
