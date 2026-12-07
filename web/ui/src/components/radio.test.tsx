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

describe("Radio の card", () => {
  const kinds = [
    { value: "root", label: "元の動画用", description: "元の動画を作るとき" },
    { value: "derive", label: "派生用", description: "派生を作るとき" },
  ] as const;

  it.each([
    { name: "選んだ枠は primary の枠と tint の地で示す", value: "root", want: "元の動画用", wantChosen: true },
    { name: "選んでいない枠は hairline の枠のまま", value: "derive", want: "元の動画用", wantChosen: false },
  ])("$name", ({ value, want, wantChosen }) => {
    render(
      <Radio
        legend="どこで使うか"
        name="kind"
        options={kinds}
        value={value}
        variant="card"
        onValueChange={vi.fn<(value: string) => void>()}
      />,
    );
    const radio = screen.getByRole<HTMLInputElement>("radio", { name: want });
    expect(radio.checked).toBe(wantChosen);
    const label = radio.closest("label");
    for (const name of ["rounded-xl", "border-border", "has-checked:border-primary", "has-checked:bg-accent"]) {
      expect(label?.classList).toContain(name);
    }
  });

  it("選択肢の名前は名前だけにし、説明は説明として読ませる", () => {
    render(
      <Radio
        legend="どこで使うか"
        name="kind"
        options={kinds}
        value="root"
        variant="card"
        onValueChange={vi.fn<(value: string) => void>()}
      />,
    );
    const radio = screen.getByRole("radio", { name: "派生用" });
    const description = screen.getByText("派生を作るとき");
    expect(description.id).not.toBe("");
    expect(radio.getAttribute("aria-describedby")).toBe(description.id);
  });

  it("説明の文を押しても、その値で onValueChange を呼ぶ", async () => {
    const user = userEvent.setup();
    const onValueChange = vi.fn<(value: string) => void>();
    render(
      <Radio
        legend="どこで使うか"
        name="kind"
        options={kinds}
        value="root"
        variant="card"
        onValueChange={onValueChange}
      />,
    );
    await user.click(screen.getByText("派生を作るとき"));
    expect(onValueChange).toHaveBeenCalledWith("derive");
  });
});

describe("Radio の説明と状態を添えた list の行", () => {
  const engines = [
    { value: "voxcpm2", label: "VoxCPM2", description: "声がよく似ます", aside: <span>準備できています</span> },
    { value: "voicevox", label: "VOICEVOX", description: "キャラクターの声です", aside: <span>起動していません</span> },
  ];

  it("名前は名前だけにし、説明と状態を説明として読ませる", () => {
    render(
      <Radio
        legend="エンジン"
        name="engine"
        options={engines}
        value="voxcpm2"
        onValueChange={vi.fn<(value: string) => void>()}
      />,
    );
    const radio = screen.getByRole("radio", { name: "VOICEVOX" });
    const ids = (radio.getAttribute("aria-describedby") ?? "").split(" ");
    expect(ids.map((id) => document.querySelector(`[id="${id}"]`)?.textContent)).toEqual([
      "キャラクターの声です",
      "起動していません",
    ]);
  });

  it("説明の文を押すと、その値で onValueChange を呼ぶ", async () => {
    const user = userEvent.setup();
    const onValueChange = vi.fn<(value: string) => void>();
    render(<Radio legend="エンジン" name="engine" options={engines} value="voxcpm2" onValueChange={onValueChange} />);
    await user.click(screen.getByText("キャラクターの声です"));
    expect(onValueChange).toHaveBeenCalledWith("voicevox");
  });
});

describe("Radio の選べない選択肢", () => {
  const engines = [
    { value: "voxcpm2", label: "VoxCPM2", description: "このPCでは使えません。", disabled: true },
    { value: "omnivoice", label: "OmniVoice", description: "このPCでは使えません。", disabled: true },
    { value: "voicevox", label: "VOICEVOX", description: "キャラクターの声です" },
  ];

  it.each([
    {
      name: "選べない選択肢を押しても onValueChange を呼ばない",
      act: (user: ReturnType<typeof userEvent.setup>) => user.click(screen.getByText("VoxCPM2")),
    },
    {
      name: "矢印のキーでも選べない選択肢には移らない",
      act: async (user: ReturnType<typeof userEvent.setup>) => {
        await user.tab();
        await user.keyboard("{ArrowUp}");
      },
    },
  ])("$name", async ({ act }) => {
    const user = userEvent.setup();
    const onValueChange = vi.fn<(value: string) => void>();
    render(<Radio legend="エンジン" name="engine" options={engines} value="voicevox" onValueChange={onValueChange} />);
    await act(user);
    expect(onValueChange).not.toHaveBeenCalled();
    expect(screen.getByRole<HTMLInputElement>("radio", { name: "VoxCPM2" }).matches(":disabled")).toBe(true);
    expect(screen.getByRole<HTMLInputElement>("radio", { name: "VOICEVOX" }).matches(":disabled")).toBe(false);
  });
});
