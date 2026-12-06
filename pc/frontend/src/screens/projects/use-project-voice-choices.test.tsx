import { cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerVoicePage, heldAnswer, queryWrapper, resetFakes, voicePage } from "./project-fakes";
import { useProjectVoiceChoices } from "./use-project-voice-choices";
import type { VoiceChoice, VoiceChoices } from "./use-project-voice-choices";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./project-fakes")).fakeVoiceService,
}));

beforeEach(resetFakes);
afterEach(cleanup);

function renderChoices(value = "") {
  const { wrapper } = queryWrapper();
  return renderHook(() => useProjectVoiceChoices(value), { wrapper });
}

// 読み込めたときの答え。欄の下の文は出さない
function loaded(choices: VoiceChoice[]): VoiceChoices {
  return { choices, loadingText: undefined, loadError: undefined, nonCommercial: false };
}

describe("useProjectVoiceChoices", () => {
  const cases: Array<{ name: string; page: unknown; value?: string; want: VoiceChoices }> = [
    {
      name: "先頭に既定の声を置き、準備のできたエンジンの声と VOICEVOX の話者を並べ、既定と同じ話者は重ねない",
      page: voicePage(),
      want: loaded([
        { value: "", label: "既定の声（VOICEVOX：ずんだもん(ノーマル)）" },
        { value: "voxcpm2:", label: "VoxCPM2：モデルの声" },
        { value: "voxcpm2:my-voice", label: "VoxCPM2：my-voice" },
        { value: "voicevox:8", label: "VOICEVOX：春日部つむぎ(ノーマル)" },
      ]),
    },
    {
      name: "既定が録音から作った声なら、その声を既定として示し、ほかの声の中に重ねない",
      page: voicePage({
        selection: { engine: "voxcpm2", voice: "my-voice", speaker: 3, voicevoxUrl: "" },
        voicevoxSpeakers: null,
      }),
      want: loaded([
        { value: "", label: "既定の声（VoxCPM2：my-voice）" },
        { value: "voxcpm2:", label: "VoxCPM2：モデルの声" },
      ]),
    },
    {
      name: "local-tts を使えず、VOICEVOX ENGINE も答えなければ、既定の声だけにし、話者は ID で示す",
      page: voicePage({ engines: null, voices: null, voicevoxSpeakers: null }),
      want: loaded([{ value: "", label: "既定の声（VOICEVOX：話者 3）" }]),
    },
    {
      name: "選んでいる声が一覧に無ければ、値を消さないよう選択肢に残す",
      page: voicePage({ voicevoxSpeakers: null }),
      value: "voicevox:8",
      want: loaded([
        { value: "", label: "既定の声（VOICEVOX：話者 3）" },
        { value: "voxcpm2:", label: "VoxCPM2：モデルの声" },
        { value: "voxcpm2:my-voice", label: "VoxCPM2：my-voice" },
        { value: "voicevox:8", label: "選んでいる声" },
      ]),
    },
    {
      name: "読み込めなければ、既定の声だけを選べるようにし、読み込めなかったことは選択肢に混ぜず欄の下の誤りで示す",
      page: new Error("失敗"),
      want: {
        choices: [{ value: "", label: "既定の声" }],
        loadingText: undefined,
        loadError: "ほかの声を読み込めませんでした。既定の声で作れます。開き直すと読み直します。",
        nonCommercial: false,
      },
    },
    {
      name: "読み込めないときに選んでいる声があれば、その値も残す",
      page: new Error("失敗"),
      value: "voicevox:8",
      want: {
        choices: [
          { value: "", label: "既定の声" },
          { value: "voicevox:8", label: "選んでいる声" },
        ],
        loadingText: undefined,
        loadError: "ほかの声を読み込めませんでした。既定の声で作れます。開き直すと読み直します。",
        nonCommercial: false,
      },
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

  it("読み込んでいる間は、既定の声だけを選べるようにして欄の下に読み込み中の文を出し、答えが来たらほかの声を足して文を消す", async () => {
    const held = heldAnswer();
    answerVoicePage(held.promise);
    const { result } = renderChoices();

    expect(result.current).toEqual({
      choices: [{ value: "", label: "既定の声" }],
      loadingText: "ほかの声を読み込んでいます。",
      loadError: undefined,
      nonCommercial: false,
    });

    held.resolve(
      voicePage({
        engines: null,
        voicevoxSpeakers: [
          { id: 3, name: "ずんだもん", style: "ノーマル", credit: "VOICEVOX:ずんだもん", nonCommercial: false },
        ],
      }),
    );

    await waitFor(() => {
      expect(result.current).toEqual(loaded([{ value: "", label: "既定の声（VOICEVOX：ずんだもん(ノーマル)）" }]));
    });
  });
});

describe("useProjectVoiceChoices の非営利の印", () => {
  const tsumugi = {
    id: 8,
    name: "春日部つむぎ",
    style: "ノーマル",
    credit: "VOICEVOX:春日部つむぎ",
    nonCommercial: false,
  };
  const no7 = { id: 29, name: "No.7", style: "ノーマル", credit: "VOICEVOX:No.7", nonCommercial: true };
  const cases: Array<{ name: string; page: unknown; value: string; want: boolean }> = [
    {
      name: "非営利だけで使える話者を選べば、印を付ける",
      page: voicePage({ voicevoxSpeakers: [tsumugi, no7] }),
      value: "voicevox:29",
      want: true,
    },
    {
      name: "営利でも使える話者なら、印を付けない",
      page: voicePage({ voicevoxSpeakers: [tsumugi, no7] }),
      value: "voicevox:8",
      want: false,
    },
    {
      name: "既定の声が非営利だけで使える話者なら、既定の声を選んでいるときも印を付ける",
      page: voicePage({
        selection: { engine: "voicevox", voice: "", speaker: 29, voicevoxUrl: "http://127.0.0.1:50021" },
        voicevoxSpeakers: [no7],
      }),
      value: "",
      want: true,
    },
    {
      name: "録音から作った声なら、印を付けない",
      page: voicePage({ voicevoxSpeakers: [no7] }),
      value: "voxcpm2:my-voice",
      want: false,
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerVoicePage(tt.page);
      const { result } = renderChoices(tt.value);

      // 読み込み中は印を付けないので、読み込み終わってから比べる
      await waitFor(() => {
        expect(result.current.loadingText).toBeUndefined();
      });
      expect(result.current.nonCommercial).toBe(tt.want);
    });
  }
});
