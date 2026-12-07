import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerCheck, holdCheck, recordingError } from "./voice-recording-fakes";
import { renderPanel, stubRecording, unstubRecording } from "./voice-recording-test-kit";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./voice-recording-fakes")).fakeVoiceService,
}));

// 中核が測った、5秒に足りない長さ
const shortSeconds = 3.2;

beforeEach(stubRecording);
afterEach(unstubRecording);

function focusedName(): string | null {
  const el = document.activeElement;
  return el instanceof HTMLButtonElement ? (el.textContent?.trim() ?? null) : (el?.tagName ?? null);
}

function pressed(name: string): HTMLElement {
  return screen.getByRole("button", { name });
}

// キーボードで「録音する」を押し、録り始めるまで待つ
async function startByKeyboard() {
  const user = userEvent.setup();
  pressed("録音する").focus();
  await user.keyboard("{Enter}");
  await waitFor(() => {
    expect(screen.getByText("録音中")).toBeTruthy();
  });
  return user;
}

// 隠したファイルの欄にファイルを入れる（「ファイルを選ぶ」が開く欄）
function chooseFile(file: File) {
  const input = document.querySelector('input[type="file"]');
  if (!(input instanceof HTMLInputElement)) {
    throw new TypeError("ファイルの欄がありません");
  }
  fireEvent.change(input, { target: { files: [file] } });
}

describe("VoiceRecordingPanel のフォーカス", () => {
  it("キーボードで「録音する」を押すと、描き替えた後の「止める」へ移す", async () => {
    renderPanel();

    await startByKeyboard();

    expect(focusedName()).toBe("止める");
  });

  const cases: Array<{ name: string; answer: unknown; want: string }> = [
    { name: "確かめたら「聞く」へ移す", answer: { seconds: 12 }, want: "聞く" },
    {
      name: "断られたら「録り直す」へ移す",
      answer: recordingError("VOICE_INVALID_RECORDING", shortSeconds),
      want: "録り直す",
    },
  ];

  for (const tt of cases) {
    it(`止めた後、答えを待つ間は「止める」に残し、${tt.name}`, async () => {
      const release = holdCheck(tt.answer);
      renderPanel();

      const user = await startByKeyboard();
      await user.keyboard("{Enter}");
      await waitFor(() => {
        expect(screen.getByText("録音の長さを確かめています")).toBeTruthy();
      });
      expect(focusedName()).toBe("止める");
      expect(pressed("止める").getAttribute("aria-disabled")).toBe("true");

      await act(async () => {
        release();
        await Promise.resolve();
      });
      await waitFor(() => {
        expect(focusedName()).toBe(tt.want);
      });
    });

    it(`ファイルを選んだ後、答えを待つ間は「ファイルを選ぶ」に残し、${tt.name}`, async () => {
      const release = holdCheck(tt.answer);
      renderPanel();

      pressed("ファイルを選ぶ").focus();
      chooseFile(new File(["voice"], "voice.wav"));
      await waitFor(() => {
        expect(screen.getByText("ファイルの長さを確かめています。")).toBeTruthy();
      });
      expect(focusedName()).toBe("ファイルを選ぶ");
      expect(pressed("録音する").getAttribute("aria-disabled")).toBe("true");

      await act(async () => {
        release();
        await Promise.resolve();
      });
      await waitFor(() => {
        expect(focusedName()).toBe(tt.want);
      });
    });
  }

  it("「録り直す」を押すと、描き替えた後の「録音する」へ移す", async () => {
    answerCheck(recordingError("VOICE_INVALID_EXT"));
    renderPanel();

    chooseFile(new File(["voice"], "voice.wav"));
    await waitFor(() => {
      expect(focusedName()).toBe("録り直す");
    });
    fireEvent.click(pressed("録り直す"));

    expect(focusedName()).toBe("録音する");
  });
});
