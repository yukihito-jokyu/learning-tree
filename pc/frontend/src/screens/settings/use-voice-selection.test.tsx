import { act, cleanup, render, renderHook, screen, waitFor } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { answerUpdate, appError, calls, queryWrapper, resetFakes, shownToasts } from "./settings-fakes";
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

const url = "http://127.0.0.1:50021";
// 2026年11月8日 10:00（日本の時刻）を UTC のミリ秒で
const createdAt = Date.parse("2026-11-08T01:00:00Z");
// VOICEVOX の話者の ID。今の話者・ほかの話者・VOICEVOX に無い話者
const currentSpeaker = 3;
const otherSpeaker = 8;
const missingSpeaker = 99;

function page(overrides: Partial<VoicePageResponse> = {}): VoicePageResponse {
  return {
    selection: { engine: "omnivoice", voice: "my-voice", speaker: currentSpeaker, voicevoxUrl: url },
    engines: [
      { engine: "voxcpm2", label: "VoxCPM2", installed: true, model: true, listening: false },
      { engine: "omnivoice", label: "OmniVoice", installed: true, model: false, listening: false },
      { engine: "voicevox", label: "VOICEVOX ENGINE", installed: false, model: false, listening: true },
    ],
    voices: [
      { name: "my-voice", seconds: 10.08, createdAt, transcript: "今日は新しいプロジェクトの進め方について" },
      { name: "calm", seconds: 9.9, createdAt: 0, transcript: "みなさん、こんにちは" },
    ],
    voicevoxSpeakers: [
      { id: currentSpeaker, name: "ずんだもん", style: "ノーマル" },
      { id: otherSpeaker, name: "春日部つむぎ", style: "ノーマル" },
    ],
    error: "",
    ...overrides,
  };
}

describe("useVoiceSelection の見せる値", () => {
  const cases: Array<{ name: string; page: VoicePageResponse; wantStatuses: EngineStatus[] }> = [
    {
      name: "doctor と VOICEVOX ENGINE の答えから、エンジンの準備の状態を決める",
      page: page(),
      wantStatuses: [
        { kind: "success", text: "準備できています" },
        { kind: "warning", text: "モデルがありません" },
        { kind: "success", text: "起動しています" },
      ],
    },
    {
      name: "local-tts を使えず VOICEVOX も答えなければ、3つとも注意にする",
      page: page({ engines: null, voices: null, voicevoxSpeakers: null, error: "uv not found" }),
      wantStatuses: [
        { kind: "warning", text: "local-tts を使えません" },
        { kind: "warning", text: "local-tts を使えません" },
        { kind: "warning", text: "起動していません" },
      ],
    },
    {
      name: "doctor に無いエンジンは、入っていないとする",
      page: page({ engines: [] }),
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
    const { result } = renderHook(() => useVoiceSelection(page()), { wrapper });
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
    const voicevox = page({ selection: { engine: "voicevox", voice: "", speaker: otherSpeaker, voicevoxUrl: url } });
    const { result } = renderHook(() => useVoiceSelection(voicevox), { wrapper });
    expect(result.current.voices?.map((v) => v.isDefault)).toEqual([false, false]);
    expect(result.current.credit).toBe("VOICEVOX:春日部つむぎ");
  });

  it("選んでいる話者が VOICEVOX に無ければ、その話者を一覧の先頭に足し、表記は出さない", () => {
    const { wrapper } = queryWrapper();
    const missing = page({ selection: { engine: "voicevox", voice: "", speaker: missingSpeaker, voicevoxUrl: url } });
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
    {
      name: "声の「既定にする」で、今のエンジンとその声を保存する",
      act: (hook) => {
        hook.makeDefault("calm");
      },
      wantSelection: { engine: "omnivoice", voice: "calm", speaker: currentSpeaker, voicevoxUrl: url },
      wantToast: "既定の声を calm にしました",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      const { wrapper } = queryWrapper();
      const { result } = renderHook(() => useVoiceSelection(page()), { wrapper });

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

  it("VOICEVOX を選んでいるときの「既定にする」は、VoxCPM2 で保存する", async () => {
    const { wrapper } = queryWrapper();
    const voicevox = page({ selection: { engine: "voicevox", voice: "", speaker: otherSpeaker, voicevoxUrl: url } });
    const { result } = renderHook(() => useVoiceSelection(voicevox), { wrapper });

    act(() => {
      result.current.makeDefault("my-voice");
    });
    await waitFor(() => {
      expect(calls).toEqual([
        {
          op: "Save",
          request: { selection: { engine: "voxcpm2", voice: "my-voice", speaker: otherSpeaker, voicevoxUrl: url } },
        },
      ]);
    });
  });

  it("今と同じエンジンを選んでも、保存しない", () => {
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceSelection(page()), { wrapper });

    act(() => {
      result.current.pickEngine("omnivoice");
    });
    expect(calls).toEqual([]);
  });

  it("保存が失敗したら、記録の値に戻して Banner に出す", async () => {
    answerUpdate(appError("VOICE_INVALID_SELECTION_SPEAKER"));
    const { wrapper } = queryWrapper();
    const { result } = renderHook(() => useVoiceSelection(page()), { wrapper });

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
    const { result } = renderHook(() => useVoiceSelection(page()), { wrapper });

    act(() => {
      result.current.pickEngine("voicevox");
    });
    await waitFor(() => {
      expect(result.current.selection.engine).toBe("voicevox");
    });
  });
});

// 既定にした後のフォーカスを見るため、フックの一覧の ref と「既定にする」だけを置く部品
function DefaultProbe() {
  const { listRef, makeDefault } = useVoiceSelection(page());
  return createElement(
    "div",
    null,
    createElement("ul", { ref: listRef, tabIndex: -1, "aria-label": "一覧" }),
    createElement(
      "button",
      {
        type: "button",
        onClick: () => {
          makeDefault("calm");
        },
      },
      "calmを既定にする",
    ),
  );
}

describe("useVoiceSelection のフォーカス", () => {
  it("既定にしたら、押したボタンが消えるので一覧へフォーカスを移す", async () => {
    const { wrapper } = queryWrapper();
    render(createElement(DefaultProbe), { wrapper });
    const button = screen.getByRole("button", { name: "calmを既定にする" });

    button.focus();
    act(() => {
      button.click();
    });
    await waitFor(() => {
      expect(document.activeElement).toBe(screen.getByRole("list", { name: "一覧" }));
    });
  });
});
