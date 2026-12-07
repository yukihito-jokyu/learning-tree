import { renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { voicePage } from "./settings-fakes";
import type { EngineOption } from "./use-voice-selection";
import type { SpecNotice } from "./use-voice-spec";
import { useVoiceSpec } from "./use-voice-spec";

const ready = { kind: "success", text: "準備できています" } as const;
const voxcpm2: EngineOption = { value: "voxcpm2", label: "VoxCPM2", description: "声がよく似ます。", status: ready };
const omnivoice: EngineOption = {
  value: "omnivoice",
  label: "OmniVoice",
  description: "メモリの少ないPC向けです。",
  status: ready,
};
const voicevox: EngineOption = {
  value: "voicevox",
  label: "VOICEVOX",
  description: "録音からは作れません。",
  status: ready,
};
const options = [voxcpm2, omnivoice, voicevox];
const notUsable = {
  description: "このPCでは使えません。",
  status: { kind: "warning", text: "性能が足りません" },
  disabled: true,
} as const;

function recommended(engine: string, clone: boolean, reason: string): Partial<VoicePageResponse> {
  return { recommended: { engine, clone, reason } };
}

describe("useVoiceSpec", () => {
  const cases: Array<{
    name: string;
    page: VoicePageResponse;
    wantCanClone: boolean;
    wantNotice: SpecNotice;
    wantOptions: EngineOption[];
  }> = [
    {
      name: "声を作れる PC では成功の知らせを出し、勧めた VoxCPM2 に「(おすすめ)」を付ける",
      page: voicePage(recommended("voxcpm2", true, "Apple M4・メモリ 32GB。おすすめのエンジンは VoxCPM2 です。")),
      wantCanClone: true,
      wantNotice: {
        kind: "success",
        title: "このPCは、録音から声を作れます",
        description: "Apple M4・メモリ 32GB。おすすめのエンジンは VoxCPM2 です。",
      },
      wantOptions: [{ ...voxcpm2, label: "VoxCPM2(おすすめ)" }, omnivoice, voicevox],
    },
    {
      name: "OmniVoice を勧めたら OmniVoice に「(おすすめ)」を付け、VoxCPM2 も選べる",
      page: voicePage(recommended("omnivoice", true, "Apple M2・メモリ 16GB。おすすめのエンジンは OmniVoice です。")),
      wantCanClone: true,
      wantNotice: {
        kind: "success",
        title: "このPCは、録音から声を作れます",
        description: "Apple M2・メモリ 16GB。おすすめのエンジンは OmniVoice です。",
      },
      wantOptions: [voxcpm2, { ...omnivoice, label: "OmniVoice(おすすめ)" }, voicevox],
    },
    {
      name: "声を作れない PC では注意の知らせを出し、VoxCPM2 と OmniVoice を選べなくする",
      page: voicePage(
        recommended(
          "voicevox",
          false,
          "メモリが 8GB で、声を作るエンジンには足りません。VOICEVOX のキャラクターの声を使います。",
        ),
      ),
      wantCanClone: false,
      wantNotice: {
        kind: "warning",
        title: "このPCでは、録音から声を作れません",
        description: "メモリが 8GB で、声を作るエンジンには足りません。VOICEVOX のキャラクターの声を使います。",
      },
      wantOptions: [{ ...voxcpm2, ...notUsable }, { ...omnivoice, ...notUsable }, voicevox],
    },
  ];

  for (const tt of cases) {
    it(tt.name, () => {
      const { result } = renderHook(() => useVoiceSpec(tt.page, options));
      expect(result.current.canClone).toBe(tt.wantCanClone);
      expect(result.current.notice).toEqual(tt.wantNotice);
      expect(result.current.engineOptions).toEqual(tt.wantOptions);
    });
  }
});
