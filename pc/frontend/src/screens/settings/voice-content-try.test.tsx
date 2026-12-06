import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type {
  VoicePageResponse,
  VoiceSelection,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { FakeAudio, audios, holdTry, otherSpeaker, queryWrapper, resetFakes, url, voicePage } from "./settings-fakes";
import { tryingText } from "./use-voice-try";
import { VoiceContent } from "./voice-content";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./settings-fakes")).fakeVoiceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(() => {
  resetFakes();
  vi.stubGlobal("Audio", FakeAudio);
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const voicevox: VoiceSelection = { engine: "voicevox", voice: "", speaker: otherSpeaker, voicevoxUrl: url };
const wavSrc = "data:audio/wav;base64,UklGRg==";

// 鳴らした WAV の中身と、止めたかを作った順に返す
function audioSources(): string[] {
  return audios.map((audio) => audio.src);
}

function audioPaused(): boolean[] {
  return audios.map((audio) => audio.paused);
}

// 声の画面の「確かめ直す」。このテストでは使わない
function onRecheck() {
  // 何もしない
}

describe("声の画面の「聞く」のフォーカスと再生", () => {
  const cases: Array<{ name: string; page: VoicePageResponse; button: string; other: string }> = [
    { name: "声の「聞く」", page: voicePage(), button: "calmを聞く", other: "my-voiceを聞く" },
    {
      name: "VOICEVOX の「試しに聞く」",
      page: voicePage({ selection: voicevox }),
      button: "試しに聞く",
      other: "calmを聞く",
    },
  ];

  for (const tt of cases) {
    it(`${tt.name}は、読ませている間も押したボタンにフォーカスを残し、返った WAV を鳴らす`, async () => {
      const release = holdTry({ wav: "UklGRg==" });
      const { wrapper } = queryWrapper();
      const { unmount } = render(createElement(VoiceContent, { page: tt.page, onRecheck }), { wrapper });
      const button = screen.getByRole("button", { name: tt.button });

      button.focus();
      act(() => {
        button.click();
      });
      // 読ませている間は押したボタンを残し、待つことを文で示す。フォーカスは body に落ちない
      await screen.findByText(tryingText);
      expect(button.getAttribute("aria-busy")).toBe("true");
      expect(button.getAttribute("aria-disabled")).toBe("true");
      expect(document.activeElement).toBe(button);
      expect(audios).toEqual([]);
      // 押したボタンには回転の印、ほかの「聞く」にも押せない印（aria-disabled と、その見た目）を付ける
      expect(button.querySelector(".animate-spin")).not.toBeNull();
      const other = screen.getByRole("button", { name: tt.other });
      expect(other.getAttribute("aria-disabled")).toBe("true");
      expect(other.className).toContain("aria-disabled:opacity-50");

      await act(async () => {
        release();
        await Promise.resolve();
      });
      await waitFor(() => {
        expect(audioSources()).toEqual([wavSrc]);
      });
      expect(screen.queryByText(tryingText)).toBeNull();
      expect(button.getAttribute("aria-busy")).toBeNull();
      expect(button.querySelector(".animate-spin")).toBeNull();
      expect(other.getAttribute("aria-disabled")).toBeNull();
      expect(document.activeElement).toBe(button);

      // 画面を閉じたら、鳴らしている WAV を止める
      unmount();
      expect(audioPaused()).toEqual([true]);
    });
  }
});
