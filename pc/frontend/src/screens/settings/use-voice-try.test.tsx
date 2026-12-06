import { act, cleanup, render, renderHook, screen, waitFor } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type {
  VoicePageResponse,
  VoiceSelection,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { ErrorText } from "../../error-messages";
import {
  FakeAudio,
  answerTry,
  audios,
  appError,
  calls,
  currentSpeaker,
  holdTry,
  otherSpeaker,
  queryWrapper,
  resetFakes,
  shownToasts,
  url,
  voicePage,
} from "./settings-fakes";
import { trialText, tryingText, useVoiceTry } from "./use-voice-try";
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

const omnivoice: VoiceSelection = { engine: "omnivoice", voice: "my-voice", speaker: currentSpeaker, voicevoxUrl: url };
const voicevox: VoiceSelection = { engine: "voicevox", voice: "", speaker: otherSpeaker, voicevoxUrl: url };
const speakers = voicePage().voicevoxSpeakers;
const wavSrc = "data:audio/wav;base64,UklGRg==";

// 鳴らした WAV の中身と、止めたかを作った順に返す
function audioSources(): string[] {
  return audios.map((audio) => audio.src);
}

function audioPaused(): boolean[] {
  return audios.map((audio) => audio.paused);
}

describe("useVoiceTry で読ませる", () => {
  const cases: Array<{
    name: string;
    selection: VoiceSelection;
    act: (result: ReturnType<typeof useVoiceTry>) => void;
    wantSelection: VoiceSelection;
    wantToast: string;
  }> = [
    {
      name: "声の「聞く」は、今のエンジンでその声を読ませる",
      selection: omnivoice,
      act: (result) => {
        result.tryVoice("calm");
      },
      wantSelection: { ...omnivoice, voice: "calm" },
      wantToast: "calm で試しの文を読みました",
    },
    {
      name: "VOICEVOX を選んでいるときの声の「聞く」は、VoxCPM2 で読ませる",
      selection: voicevox,
      act: (result) => {
        result.tryVoice("my-voice");
      },
      wantSelection: { ...voicevox, engine: "voxcpm2", voice: "my-voice" },
      wantToast: "my-voice で試しの文を読みました",
    },
    {
      name: "VOICEVOX の「試しに聞く」は、選んでいる話者で読ませる",
      selection: voicevox,
      act: (result) => {
        result.tryVoicevox();
      },
      wantSelection: voicevox,
      wantToast: "春日部つむぎ(ノーマル) で試しの文を読みました",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerTry({ wav: "UklGRg==" });
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useVoiceTry({ selection: tt.selection, speakers }), { wrapper });

      act(() => {
        tt.act(result.current);
      });
      await waitFor(() => {
        expect(audioSources()).toEqual([wavSrc]);
      });
      expect(calls).toEqual([{ op: "Try", request: { text: trialText, selection: tt.wantSelection } }]);
      expect(shownToasts).toEqual([tt.wantToast]);
      expect(result.current.tryErrorText).toBeNull();
    });
  }

  it("続けて読ませると、前の WAV を止めてから次を鳴らす", async () => {
    answerTry({ wav: "UklGRg==" });
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceTry({ selection: omnivoice, speakers }), { wrapper });

    act(() => {
      result.current.tryVoice("calm");
    });
    await waitFor(() => {
      expect(audios).toHaveLength(1);
    });
    act(() => {
      result.current.tryVoice("calm");
    });
    await waitFor(() => {
      expect(audioPaused()).toEqual([true, false]);
    });
  });
});

describe("useVoiceTry の読ませている間", () => {
  const cases: Array<{
    name: string;
    selection: VoiceSelection;
    act: (result: ReturnType<typeof useVoiceTry>) => void;
    wantVoice: string | null;
    wantVoicevox: boolean;
  }> = [
    {
      name: "声を読ませている間は、その声の名前を返す",
      selection: omnivoice,
      act: (result) => {
        result.tryVoice("calm");
      },
      wantVoice: "calm",
      wantVoicevox: false,
    },
    {
      name: "VOICEVOX を読ませている間は、VOICEVOX を読ませていると返す",
      selection: voicevox,
      act: (result) => {
        result.tryVoicevox();
      },
      wantVoice: null,
      wantVoicevox: true,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const release = holdTry({ wav: "UklGRg==" });
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useVoiceTry({ selection: tt.selection, speakers }), { wrapper });

      act(() => {
        tt.act(result.current);
      });
      await waitFor(() => {
        expect(result.current.trying).toBe(true);
      });
      expect(result.current.tryingVoice).toBe(tt.wantVoice);
      expect(result.current.tryingVoicevox).toBe(tt.wantVoicevox);

      // 読ませている間に押しても、もう1つは送らない
      act(() => {
        result.current.tryVoice("my-voice");
        result.current.tryVoicevox();
      });
      expect(calls).toHaveLength(1);

      await act(async () => {
        release();
        await Promise.resolve();
      });
      await waitFor(() => {
        expect(result.current.trying).toBe(false);
      });
      expect(audios).toHaveLength(1);
    });
  }
});

describe("useVoiceTry の誤り", () => {
  const cases: Array<{ name: string; selection: VoiceSelection; code: string; want: ErrorText }> = [
    {
      name: "VOICEVOX が答えなければ、起動を促す",
      selection: voicevox,
      code: "TTS_NOT_READY",
      want: {
        title: "VOICEVOX が起動していません。",
        description: "このPCで VOICEVOX を起動してから、確かめ直してください。",
      },
    },
    {
      name: "local-tts を使えなければ、エンジンの準備の状態を確かめるよう促す",
      selection: omnivoice,
      code: "TTS_NOT_READY",
      want: {
        title: "声を作るエンジンを使えません。",
        description: "この画面を開き直して、エンジンの準備の状態を確かめてください。",
      },
    },
    {
      name: "local-tts が読めなければ、読めなかったことを示す",
      selection: omnivoice,
      code: "INTERNAL",
      want: {
        title: "試しの文を読めませんでした。",
        description: "エンジンの準備の状態を確かめてから、もう一度お試しください。",
      },
    },
    {
      name: "ほかの誤りは、コードの文を示す",
      selection: voicevox,
      code: "VOICE_INVALID_SELECTION_SPEAKER",
      want: { title: "この話者は VOICEVOX にありません。", description: "話者の一覧から選び直してください。" },
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerTry(appError(tt.code));
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useVoiceTry({ selection: tt.selection, speakers }), { wrapper });

      act(() => {
        if (tt.selection.engine === "voicevox") {
          result.current.tryVoicevox();
        } else {
          result.current.tryVoice("my-voice");
        }
      });
      await waitFor(() => {
        expect(result.current.tryErrorText).toEqual(tt.want);
      });
      expect(audios).toEqual([]);
      expect(shownToasts).toEqual([]);
    });
  }

  it("読ませ直すと、前の誤りを消す", async () => {
    answerTry(appError("INTERNAL"));
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceTry({ selection: omnivoice, speakers }), { wrapper });

    act(() => {
      result.current.tryVoice("my-voice");
    });
    await waitFor(() => {
      expect(result.current.tryErrorText).not.toBeNull();
    });
    const release = holdTry({ wav: "UklGRg==" });
    act(() => {
      result.current.tryVoice("my-voice");
    });
    await waitFor(() => {
      expect(result.current.tryErrorText).toBeNull();
    });
    await act(async () => {
      release();
      await Promise.resolve();
    });
  });
});

// 声の画面の「確かめ直す」。このテストでは使わない
function onRecheck() {
  // 何もしない
}

describe("声の画面の「聞く」のフォーカスと再生", () => {
  const cases: Array<{ name: string; page: VoicePageResponse; button: string }> = [
    { name: "声の「聞く」", page: voicePage(), button: "calmを聞く" },
    { name: "VOICEVOX の「試しに聞く」", page: voicePage({ selection: voicevox }), button: "試しに聞く" },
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

      await act(async () => {
        release();
        await Promise.resolve();
      });
      await waitFor(() => {
        expect(audioSources()).toEqual([wavSrc]);
      });
      expect(screen.queryByText(tryingText)).toBeNull();
      expect(button.getAttribute("aria-busy")).toBeNull();
      expect(document.activeElement).toBe(button);

      // 画面を閉じたら、鳴らしている WAV を止める
      unmount();
      expect(audioPaused()).toEqual([true]);
    });
  }
});
