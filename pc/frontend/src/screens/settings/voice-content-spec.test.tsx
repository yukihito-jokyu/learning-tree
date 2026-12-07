import { cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerUpdate, appError, calls, queryWrapper, resetFakes, voicePage } from "./settings-fakes";
import { VoiceContent } from "./voice-content";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./settings-fakes")).fakeVoiceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

// 設計書の確認条件「メモリが8GiB…」の、voicevox を勧めた PC の声の画面
const cannotClonePage = voicePage({
  recommended: {
    engine: "voicevox",
    clone: false,
    reason: "メモリが 8GB で、声を作るエンジンには足りません。VOICEVOX のキャラクターの声を使います。",
  },
  selection: { engine: "voicevox", voice: "", speaker: 3, voicevoxUrl: "http://127.0.0.1:50021" },
});

function renderContent(page = cannotClonePage) {
  render(<VoiceContent page={page} onRecheck={vi.fn<() => void>()} />, { wrapper: queryWrapper().wrapper });
}

describe("声を作れない PC の声の画面", () => {
  it("注意の知らせと理由を出し、VoxCPM2 と OmniVoice を選べなくする", () => {
    renderContent();
    expect(screen.getByText("このPCでは、録音から声を作れません")).toBeTruthy();
    expect(screen.getByText(/メモリが 8GB で/u)).toBeTruthy();
    for (const name of ["VoxCPM2", "OmniVoice"]) {
      expect(screen.getByRole<HTMLInputElement>("radio", { name }).disabled).toBe(true);
    }
    expect(screen.getByRole<HTMLInputElement>("radio", { name: "VOICEVOX" }).disabled).toBe(false);
    expect(screen.getAllByText("このPCでは使えません。").map((e) => e.id === "")).toEqual([false, false]);
  });

  it("録音から作った声の「既定にする」を押せなくし、押しても保存しない", async () => {
    const user = userEvent.setup();
    renderContent();
    expect(screen.getByText("このPCでは、録音から作った声で読み上げられません。")).toBeTruthy();
    const button = screen.getByRole<HTMLButtonElement>("button", { name: "my-voiceを既定にする" });
    expect(button.disabled).toBe(true);
    await user.click(button);
    expect(calls).toEqual([]);
  });

  it("録音から作った声の「聞く」を押せなくし、押しても読ませない", async () => {
    const user = userEvent.setup();
    renderContent();
    const button = screen.getByRole<HTMLButtonElement>("button", { name: "my-voiceを聞く" });
    expect(button.disabled).toBe(true);
    await user.click(button);
    expect(calls).toEqual([]);
  });

  it("中核がエンジンを断ったときの文は、選べないエンジンを勧めない", async () => {
    const user = userEvent.setup();
    answerUpdate(appError("VOICE_INVALID_SELECTION_ENGINE"));
    renderContent();
    await user.selectOptions(screen.getByRole("combobox", { name: "話者" }), "8");
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("このPCで使えるエンジンから選び直してください。");
    expect(alert.textContent).not.toMatch(/VoxCPM2|OmniVoice/u);
  });

  it("キーボードだけで、選べるエンジン（VOICEVOX）に止まり、選べないエンジンは飛ばす", async () => {
    const user = userEvent.setup();
    renderContent();
    await user.tab();
    expect(document.activeElement).toBe(screen.getByRole("radio", { name: "VOICEVOX" }));
  });
});

describe("声を作れる PC の声の画面", () => {
  it("成功の知らせを出し、勧めた VoxCPM2 に「(おすすめ)」を付ける", () => {
    renderContent(voicePage());
    expect(screen.getByText("このPCは、録音から声を作れます")).toBeTruthy();
    expect(screen.getByRole<HTMLInputElement>("radio", { name: "VoxCPM2(おすすめ)" }).disabled).toBe(false);
    expect(screen.queryByText("このPCでは、録音から作った声で読み上げられません。")).toBeNull();
    expect(screen.getByRole<HTMLButtonElement>("button", { name: "my-voiceを聞く" }).disabled).toBe(false);
  });
});
