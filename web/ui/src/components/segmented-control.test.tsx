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

// aria-describedby の id が指す文を、並んだ順につなぐ
function descriptionOf(element: HTMLElement) {
  return (element.getAttribute("aria-describedby") ?? "")
    .split(" ")
    .filter(Boolean)
    .map((id) => document.querySelector(`[id="${id}"]`)?.textContent ?? "");
}

const agentOptions = [
  { value: "claude_code", label: "Claude Code", description: "つながっています" },
  { value: "codex", label: "Codex", description: "つながっていません" },
] as const;

type AgentValue = (typeof agentOptions)[number]["value"];

describe("SegmentedControl の説明と誤り", () => {
  it.each([
    {
      name: "誤りも説明も無ければ、誤りの文と枠を出さず、radiogroup も選択肢も何も結ばない",
      options,
      error: undefined,
      wantInvalid: null,
      wantDescriptions: [[], [], []],
    },
    {
      name: "空白だけの誤りは、無いものとして扱う",
      options,
      error: "  ",
      wantInvalid: null,
      wantDescriptions: [[], [], []],
    },
    {
      name: "誤りがあれば、台に誤りの枠を付けて下に文を出し、radiogroup を誤りにして、どの選択肢にも誤りの文を結ぶ",
      options,
      error: "作成のAIが正しくありません。",
      wantInvalid: "true",
      wantDescriptions: [
        ["作成のAIが正しくありません。"],
        ["作成のAIが正しくありません。"],
        ["作成のAIが正しくありません。"],
      ],
    },
    {
      name: "説明は名前に入れずに説明として読ませ、誤りがあれば説明の後に誤りを読ませる",
      options: agentOptions,
      error: "作成のAIが正しくありません。",
      wantInvalid: "true",
      wantDescriptions: [
        ["つながっています", "作成のAIが正しくありません。"],
        ["つながっていません", "作成のAIが正しくありません。"],
      ],
    },
  ])("$name", ({ options: given, error, wantInvalid, wantDescriptions }) => {
    render(
      <SegmentedControl<string>
        legend="作成のAI"
        name="agent"
        options={given}
        value={given[0].value}
        error={error}
        onValueChange={vi.fn<(value: string) => void>()}
      />,
    );
    const group = screen.getByRole("radiogroup", { name: "作成のAI" });
    expect(group.getAttribute("aria-invalid")).toBe(wantInvalid);
    // 誤りのときだけ、台に誤りの枠を付ける（ring で描くので台の高さは変わらない）
    expect(["ring-1", "ring-destructive"].map((name) => group.classList.contains(name))).toEqual([
      wantInvalid === "true",
      wantInvalid === "true",
    ]);
    const radios = screen.getAllByRole("radio");
    expect(radios.map((radio) => descriptionOf(radio))).toEqual(wantDescriptions);
    // 読み上げの名前は選択肢の名前だけ（説明を含めない）
    expect(given.map((option) => screen.getByRole("radio", { name: option.label }))).toEqual(radios);
    expect(screen.queryByText("作成のAIが正しくありません。") !== null).toBe(wantInvalid === "true");
  });
});

describe("SegmentedControl の ref と押せなくする指定", () => {
  it("ref は選ばれている選択肢の radio に付き、選び直すとその radio に付き直す", () => {
    const ref = { current: null as HTMLInputElement | null };
    const view = render(
      <SegmentedControl<AgentValue>
        ref={ref}
        legend="作成のAI"
        name="agent"
        options={agentOptions}
        value="claude_code"
        onValueChange={vi.fn<(value: AgentValue) => void>()}
      />,
    );
    expect(ref.current).toBe(screen.getByRole("radio", { name: "Claude Code" }));
    view.rerender(
      <SegmentedControl<AgentValue>
        ref={ref}
        legend="作成のAI"
        name="agent"
        options={agentOptions}
        value="codex"
        onValueChange={vi.fn<(value: AgentValue) => void>()}
      />,
    );
    expect(ref.current).toBe(screen.getByRole("radio", { name: "Codex" }));
  });

  it("誤りが出ても、選択肢の radio は作り直さない（誤りを描いた直後に移したフォーカスが残る）", () => {
    const view = render(
      <SegmentedControl
        legend="並び順"
        name="sort"
        options={options}
        value="opened"
        onValueChange={vi.fn<(value: Sort) => void>()}
      />,
    );
    const before = screen.getByRole("radio", { name: "最近開いた順" });
    before.focus();
    view.rerender(
      <SegmentedControl
        legend="並び順"
        name="sort"
        options={options}
        value="opened"
        error="選べません"
        onValueChange={vi.fn<(value: Sort) => void>()}
      />,
    );
    expect(screen.getByRole("radio", { name: "最近開いた順" })).toBe(before);
    expect(document.activeElement).toBe(before);
  });

  it("押せなくすると、どの選択肢も押せず、押しても onValueChange を呼ばない", async () => {
    const user = userEvent.setup();
    const onValueChange = vi.fn<(value: Sort) => void>();
    render(
      <SegmentedControl
        legend="並び順"
        name="sort"
        options={options}
        value="opened"
        disabled
        onValueChange={onValueChange}
      />,
    );
    expect(screen.getAllByRole<HTMLInputElement>("radio").map((radio) => radio.matches(":disabled"))).toEqual([
      true,
      true,
      true,
    ]);
    await user.click(screen.getByText("名前順"));
    expect(onValueChange).not.toHaveBeenCalled();
  });
});
