import { cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { VoicevoxSpeakerResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { queryWrapper, resetFakes, url, voicePage } from "./settings-fakes";
import { useVoiceSelection } from "./use-voice-selection";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./settings-fakes")).fakeVoiceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

beforeEach(resetFakes);
afterEach(cleanup);

describe("useVoiceSelection の表記", () => {
  const creditCases: Array<{
    name: string;
    speaker: VoicevoxSpeakerResponse;
    wantCredit: string;
    wantNonCommercial: boolean;
  }> = [
    {
      name: "表記は中核が表記の表から作ったものを出す",
      speaker: {
        id: 20,
        name: "もち子さん",
        style: "ノーマル",
        credit: "VOICEVOX:もち子(cv 明日葉よもぎ)",
        nonCommercial: false,
      },
      wantCredit: "VOICEVOX:もち子(cv 明日葉よもぎ)",
      wantNonCommercial: false,
    },
    {
      name: "非営利の目的だけで使える話者なら、そのことを示す",
      speaker: { id: 29, name: "No.7", style: "ノーマル", credit: "VOICEVOX:No.7", nonCommercial: true },
      wantCredit: "VOICEVOX:No.7",
      wantNonCommercial: true,
    },
  ];
  for (const tt of creditCases) {
    it(tt.name, () => {
      const { wrapper } = queryWrapper();
      const page = voicePage({
        selection: { engine: "voicevox", voice: "", speaker: tt.speaker.id, voicevoxUrl: url },
        voicevoxSpeakers: [tt.speaker],
      });
      const { result } = renderHook(() => useVoiceSelection(page), { wrapper });
      expect([result.current.credit, result.current.nonCommercial]).toEqual([tt.wantCredit, tt.wantNonCommercial]);
    });
  }
});
