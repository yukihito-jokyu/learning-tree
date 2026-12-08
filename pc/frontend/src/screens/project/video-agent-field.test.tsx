import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { useRef, useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
import { agents } from "../../agents";
import type { Agent } from "../../agents";
import { disconnectedAgentText } from "./video-create-fields";
import { VideoAgentField } from "./video-agent-field";

afterEach(cleanup);

// 欄を、選んだ値を持つ親と、誤りの後に欄へ戻すボタンと一緒に置く
type Options = ReadonlyArray<{ value: Agent; label: string; description?: string }>;

function Harness({
  initial,
  error,
  options = agents,
}: {
  initial: Agent;
  error: string | undefined;
  options?: Options;
}) {
  const [value, setValue] = useState<Agent>(initial);
  const ref = useRef<HTMLInputElement>(null);
  return (
    <>
      <VideoAgentField ref={ref} options={options} value={value} error={error} onChange={setValue} />
      <button
        type="button"
        onClick={() => {
          ref.current?.focus();
        }}
      >
        欄へ戻す
      </button>
      <output>{value}</output>
    </>
  );
}

const checkedName = () =>
  screen
    .getAllByRole<HTMLInputElement>("radio")
    .filter((radio) => radio.checked)
    .map((radio) => radio.labels?.[0]?.textContent);

describe("VideoAgentField", () => {
  it.each([
    {
      name: "初めは渡した値を選び、名前「作成のAI」のまとまりに2つを並べる",
      initial: "claude_code" as const,
      want: "Claude Code",
    },
    { name: "Codex を渡せば Codex を選ぶ", initial: "codex" as const, want: "Codex" },
  ])("$name", ({ initial, want }) => {
    render(<Harness initial={initial} error={undefined} />);
    expect(screen.getByRole("radiogroup", { name: "作成のAI" })).toBeTruthy();
    expect(screen.getAllByRole("radio").map((radio) => radio.getAttribute("value"))).toEqual(["claude_code", "codex"]);
    expect(checkedName()).toEqual([want]);
  });

  it("Tab で選んでいる AI に止まり、右の矢印で Codex に選び直す", async () => {
    const user = userEvent.setup();
    render(<Harness initial="claude_code" error={undefined} />);
    await user.tab();
    expect(document.activeElement).toBe(screen.getByRole("radio", { name: "Claude Code" }));
    await user.keyboard("{ArrowRight}");
    expect(screen.getByRole("status").textContent).toBe("codex");
    expect(checkedName()).toEqual(["Codex"]);
  });

  it("誤りは欄の下に出し、ref で戻ると選んでいる AI に着いて、その説明が誤りの文になる", async () => {
    const user = userEvent.setup();
    render(<Harness initial="codex" error="作成のAIが正しくありません。" />);
    expect(screen.getByText("作成のAIが正しくありません。")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "欄へ戻す" }));
    const focused = document.activeElement;
    expect(focused).toBe(screen.getByRole("radio", { name: "Codex" }));
    const describedBy = focused?.getAttribute("aria-describedby") ?? "";
    expect(document.querySelector(`[id="${describedBy}"]`)?.textContent).toBe("作成のAIが正しくありません。");
  });

  it("つながっていない AI には、名前の下に文を添えて説明として読ませ、名前は AI の名前のまま", () => {
    render(
      <Harness
        initial="claude_code"
        error={undefined}
        options={[
          { value: "claude_code", label: "Claude Code", description: undefined },
          { value: "codex", label: "Codex", description: disconnectedAgentText },
        ]}
      />,
    );
    const codex = screen.getByRole("radio", { name: "Codex" });
    const describedBy = codex.getAttribute("aria-describedby") ?? "";
    expect(document.querySelector(`[id="${describedBy}"]`)?.textContent).toBe(disconnectedAgentText);
    expect(screen.getByRole("radio", { name: "Claude Code" }).getAttribute("aria-describedby")).toBeNull();
  });
});
