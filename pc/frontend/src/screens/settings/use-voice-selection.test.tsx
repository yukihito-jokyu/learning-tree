import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import {
  answerUpdate,
  appError,
  calls,
  currentSpeaker,
  missingSpeaker,
  otherSpeaker,
  queryWrapper,
  resetFakes,
  shownToasts,
  url,
  voicePage,
} from "./settings-fakes";
import type { EngineStatus } from "./use-voice-selection";
import { useVoiceSelection } from "./use-voice-selection";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./settings-fakes")).fakeVoiceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

describe("useVoiceSelection の見せる値", () => {
  const cases: Array<{ name: string; page: VoicePageResponse; wantStatuses: EngineStatus[] }> = [
    {
      name: "doctor と VOICEVOX ENGINE の答えから、エンジンの準備の状態を決める",
      page: voicePage(),
      wantStatuses: [
        { kind: "success", text: "準備できています" },
        { kind: "warning", text: "モデルがありません" },
        { kind: "success", text: "起動しています" },
      ],
    },
    {
      name: "local-tts を使えず VOICEVOX も答えなければ、3つとも注意にする",
      page: voicePage({ engines: null, voices: null, voicevoxSpeakers: null, error: "uv not found" }),
      wantStatuses: [
        { kind: "warning", text: "local-tts を使えません" },
        { kind: "warning", text: "local-tts を使えません" },
        { kind: "warning", text: "起動していません" },
      ],
    },
    {
      name: "doctor に無いエンジンは、入っていないとする",
      page: voicePage({ engines: [] }),
      wantStatuses: [
        { kind: "warning", text: "入っていません" },
        { kind: "warning", text: "入っていません" },
        { kind: "success", text: "起動しています" },
      ],
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useVoiceSelection(tt.page), { wrapper });
      expect(result.current.engineOptions.map((option) => option.status)).toEqual(tt.wantStatuses);
    });
  }

  it("録音から作った声の、長さと登録の日と既定を並べる", () => {
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceSelection(voicePage()), { wrapper });
    expect(result.current.voices).toEqual([
      {
        name: "my-voice",
        meta: "10.1秒・11月8日(日)に登録",
        transcript: "今日は新しいプロジェクトの進め方について",
        isDefault: true,
      },
      { name: "calm", meta: "9.9秒", transcript: "みなさん、こんにちは", isDefault: false },
    ]);
  });

  it("VOICEVOX を選んでいるときは、録音から作った声を既定として示さない", () => {
    const { wrapper } = queryWrapper();
    const voicevox = voicePage({
      selection: { engine: "voicevox", voice: "", speaker: otherSpeaker, voicevoxUrl: url },
    });
    const { result } = renderHook(() => useVoiceSelection(voicevox), { wrapper });
    expect(result.current.voices?.map((v) => v.isDefault)).toEqual([false, false]);
    expect(result.current.credit).toBe("VOICEVOX:春日部つむぎ");
  });

  it("選んでいる話者が VOICEVOX に無ければ、その話者を一覧の先頭に足し、表記は出さない", () => {
    const { wrapper } = queryWrapper();
    const missing = voicePage({
      selection: { engine: "voicevox", voice: "", speaker: missingSpeaker, voicevoxUrl: url },
    });
    const { result } = renderHook(() => useVoiceSelection(missing), { wrapper });
    expect(result.current.speakerOptions?.map((s) => s.label)).toEqual([
      "話者 99(VOICEVOX にありません)",
      "ずんだもん(ノーマル)",
      "春日部つむぎ(ノーマル)",
    ]);
    expect(result.current.credit).toBeNull();
  });
});

describe("useVoiceSelection の保存", () => {
  const cases: Array<{
    name: string;
    act: (hook: ReturnType<typeof useVoiceSelection>) => void;
    wantSelection: unknown;
    wantToast: string;
  }> = [
    {
      name: "OmniVoice から VoxCPM2 に変えると、声の名前を保って保存する",
      act: (hook) => {
        hook.pickEngine("voxcpm2");
      },
      wantSelection: { engine: "voxcpm2", voice: "my-voice", speaker: currentSpeaker, voicevoxUrl: url },
      wantToast: "使うエンジンを VoxCPM2 にしました",
    },
    {
      name: "VOICEVOX に変えると、声の名前を外して話者の ID で保存する",
      act: (hook) => {
        hook.pickEngine("voicevox");
      },
      wantSelection: { engine: "voicevox", voice: "", speaker: currentSpeaker, voicevoxUrl: url },
      wantToast: "使うエンジンを VOICEVOX にしました",
    },
    {
      name: "話者を選ぶと、その話者の ID で保存する",
      act: (hook) => {
        hook.pickSpeaker(otherSpeaker);
      },
      wantSelection: { engine: "omnivoice", voice: "my-voice", speaker: otherSpeaker, voicevoxUrl: url },
      wantToast: "話者を 春日部つむぎ(ノーマル) にしました",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useVoiceSelection(voicePage()), { wrapper });

      act(() => {
        tt.act(result.current);
      });
      await waitFor(() => {
        expect(shownToasts).toEqual([tt.wantToast]);
      });
      expect(calls).toEqual([{ op: "Save", request: { selection: tt.wantSelection } }]);
      expect(result.current.bannerText).toBeNull();
    });
  }

  it("今と同じエンジンを選んでも、保存しない", () => {
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceSelection(voicePage()), { wrapper });

    act(() => {
      result.current.pickEngine("omnivoice");
    });
    expect(calls).toEqual([]);
  });

  it("保存が失敗したら、記録の値に戻して Banner に出す", async () => {
    answerUpdate(appError("VOICE_INVALID_SELECTION_SPEAKER"));
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceSelection(voicePage()), { wrapper });

    act(() => {
      result.current.pickSpeaker(missingSpeaker);
    });
    await waitFor(() => {
      expect(result.current.bannerText).toEqual({
        title: "この話者は VOICEVOX にありません。",
        description: "話者の一覧から選び直してください。",
      });
    });
    expect(result.current.selection.speaker).toBe(currentSpeaker);
    expect(shownToasts).toEqual([]);
  });

  it("保存の間は、選んだ値を出す", async () => {
    // 答えを返さない保存
    const held: Array<(value: null) => void> = [];
    answerUpdate(
      new Promise<null>((resolve) => {
        held.push(resolve);
      }),
    );
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceSelection(voicePage()), { wrapper });

    act(() => {
      result.current.pickEngine("voicevox");
    });
    await waitFor(() => {
      expect(result.current.selection.engine).toBe("voicevox");
    });
  });
});

describe("useVoiceSelection の VOICEVOX へ戻すときの話者", () => {
  it("VOICEVOX からほかのエンジンへ移って戻しても、選んでいた話者で保存する", async () => {
    const { wrapper } = queryWrapper();
    let current = voicePage({
      selection: { engine: "voicevox", voice: "", speaker: currentSpeaker, voicevoxUrl: url },
    });
    const { result, rerender } = renderHook(() => useVoiceSelection(current), { wrapper });

    // 話者を選ぶ → OmniVoice に移る（中核は話者を記録しないので、読み直すと既定の 3 になる） → VOICEVOX に戻す
    act(() => {
      result.current.pickSpeaker(otherSpeaker);
    });
    const voicevox8 = { engine: "voicevox", voice: "", speaker: otherSpeaker, voicevoxUrl: url };
    await waitFor(() => {
      expect(calls.at(-1)).toEqual({ op: "Save", request: { selection: voicevox8 } });
    });
    current = voicePage({ selection: voicevox8 });
    rerender();
    act(() => {
      result.current.pickEngine("omnivoice");
    });
    await waitFor(() => {
      expect(calls.at(-1)).toEqual({ op: "Save", request: { selection: { ...voicevox8, engine: "omnivoice" } } });
    });
    current = voicePage({ selection: { engine: "omnivoice", voice: "", speaker: currentSpeaker, voicevoxUrl: url } });
    rerender();
    act(() => {
      result.current.pickEngine("voicevox");
    });
    await waitFor(() => {
      expect(calls.at(-1)).toEqual({ op: "Save", request: { selection: voicevox8 } });
    });
  });

  const backCases: Array<{ name: string; speakers: VoicePageResponse["voicevoxSpeakers"]; wantSpeaker: number }> = [
    {
      name: "覚えている話者が ENGINE に無ければ、一覧の先頭の話者で VOICEVOX に戻す",
      speakers: [
        {
          id: otherSpeaker,
          name: "春日部つむぎ",
          style: "ノーマル",
          credit: "VOICEVOX:春日部つむぎ",
          nonCommercial: false,
        },
      ],
      wantSpeaker: otherSpeaker,
    },
    {
      name: "ENGINE が答えなければ、覚えている話者のまま VOICEVOX に戻す",
      speakers: null,
      wantSpeaker: currentSpeaker,
    },
  ];

  for (const tt of backCases) {
    it(tt.name, async () => {
      const { wrapper } = queryWrapper();
      const omnivoice = voicePage({ voicevoxSpeakers: tt.speakers });
      const { result } = renderHook(() => useVoiceSelection(omnivoice), { wrapper });

      act(() => {
        result.current.pickEngine("voicevox");
      });
      await waitFor(() => {
        expect(calls).toEqual([
          {
            op: "Save",
            request: { selection: { engine: "voicevox", voice: "", speaker: tt.wantSpeaker, voicevoxUrl: url } },
          },
        ]);
      });
    });
  }

  it("開いたときの値が古くても、VOICEVOX から離れる前の話者に戻す", async () => {
    const { wrapper } = queryWrapper();
    // 前に開いたときの読み込み（話者 3）で描き、読み直して話者 8 になった
    let current = voicePage({
      selection: { engine: "voicevox", voice: "", speaker: currentSpeaker, voicevoxUrl: url },
    });
    const { result, rerender } = renderHook(() => useVoiceSelection(current), { wrapper });
    const voicevox8 = { engine: "voicevox", voice: "", speaker: otherSpeaker, voicevoxUrl: url };
    current = voicePage({ selection: voicevox8 });
    rerender();

    act(() => {
      result.current.pickEngine("omnivoice");
    });
    await waitFor(() => {
      expect(calls).toHaveLength(1);
    });
    current = voicePage({ selection: { engine: "omnivoice", voice: "", speaker: currentSpeaker, voicevoxUrl: url } });
    rerender();
    act(() => {
      result.current.pickEngine("voicevox");
    });
    await waitFor(() => {
      expect(calls.at(-1)).toEqual({ op: "Save", request: { selection: voicevox8 } });
    });
  });
});
