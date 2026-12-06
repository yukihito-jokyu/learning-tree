import { cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerVoicePage, heldAnswer, queryWrapper, resetFakes, voicePage } from "./project-fakes";
import { useProjectVoiceChoices } from "./use-project-voice-choices";
import type { VoiceChoice } from "./use-project-voice-choices";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./project-fakes")).fakeVoiceService,
}));

beforeEach(resetFakes);
afterEach(cleanup);

function renderChoices(value = "") {
  const { wrapper } = queryWrapper();
  return renderHook(() => useProjectVoiceChoices(value), { wrapper });
}

describe("useProjectVoiceChoices", () => {
  const cases: Array<{ name: string; page: unknown; value?: string; want: VoiceChoice[] }> = [
    {
      name: "先頭に既定の声を置き、準備のできたエンジンの声と VOICEVOX の話者を並べ、既定と同じ話者は重ねない",
      page: voicePage(),
      want: [
        { value: "", label: "既定の声（VOICEVOX：ずんだもん(ノーマル)）" },
        { value: "voxcpm2:", label: "VoxCPM2：モデルの声" },
        { value: "voxcpm2:my-voice", label: "VoxCPM2：my-voice" },
        { value: "voicevox:8", label: "VOICEVOX：春日部つむぎ(ノーマル)" },
      ],
    },
    {
      name: "既定が録音から作った声なら、その声を既定として示し、ほかの声の中に重ねない",
      page: voicePage({
        selection: { engine: "voxcpm2", voice: "my-voice", speaker: 3, voicevoxUrl: "" },
        voicevoxSpeakers: null,
      }),
      want: [
        { value: "", label: "既定の声（VoxCPM2：my-voice）" },
        { value: "voxcpm2:", label: "VoxCPM2：モデルの声" },
      ],
    },
    {
      name: "local-tts を使えず、VOICEVOX ENGINE も答えなければ、既定の声だけにし、話者は ID で示す",
      page: voicePage({ engines: null, voices: null, voicevoxSpeakers: null }),
      want: [{ value: "", label: "既定の声（VOICEVOX：話者 3）" }],
    },
    {
      name: "選んでいる声が一覧に無ければ、値を消さないよう選択肢に残す",
      page: voicePage({ voicevoxSpeakers: null }),
      value: "voicevox:8",
      want: [
        { value: "", label: "既定の声（VOICEVOX：話者 3）" },
        { value: "voxcpm2:", label: "VoxCPM2：モデルの声" },
        { value: "voxcpm2:my-voice", label: "VoxCPM2：my-voice" },
        { value: "voicevox:8", label: "選んでいる声" },
      ],
    },
    {
      name: "読み込めなければ、既定の声だけを選べるようにする",
      page: new Error("失敗"),
      want: [{ value: "", label: "既定の声（ほかの声を読み込めませんでした）" }],
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerVoicePage(tt.page);
      const { result } = renderChoices(tt.value);

      await waitFor(() => {
        expect(result.current).toEqual(tt.want);
      });
    });
  }

  it("読み込んでいる間は、既定の声だけを選べるようにし、答えが来たらほかの声を足す", async () => {
    const held = heldAnswer();
    answerVoicePage(held.promise);
    const { result } = renderChoices();

    expect(result.current).toEqual([{ value: "", label: "既定の声（ほかの声を読み込んでいます）" }]);

    held.resolve(voicePage({ engines: null, voicevoxSpeakers: [{ id: 3, name: "ずんだもん", style: "ノーマル" }] }));

    await waitFor(() => {
      expect(result.current).toEqual([{ value: "", label: "既定の声（VOICEVOX：ずんだもん(ノーマル)）" }]);
    });
  });
});
