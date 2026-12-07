import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useAddVoiceMutation, voiceKeys } from "../../queries/voice";
import { queryWrapper } from "./settings-fakes";
import { answerAdd, recordingError, resetRecordingFakes } from "./voice-recording-fakes";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./voice-recording-fakes")).fakeVoiceService,
}));

const request = { name: "my-voice-2", transcript: "こんにちは。", recording: btoa("voice"), ext: "wav", consent: true };

// 失敗の答えでも読み直すかだけを見るので、mutateAsync の失敗は捨てる
const ignore = (): null => null;

beforeEach(resetRecordingFakes);
afterEach(() => {
  vi.restoreAllMocks();
});

// voice add が声を作り終えてから失敗すると、声は local-tts に残って一覧に入るので、失敗でも読み直す
describe("useAddVoiceMutation の声の一覧の読み直し", () => {
  const cases: Array<{ name: string; answer: unknown }> = [
    {
      name: "登録できたら読み直す",
      answer: { name: "my-voice-2", seconds: 12, engine: "voxcpm2", sample: btoa("RIFF") },
    },
    { name: "声を作れなかったときも読み直す", answer: recordingError("VOICE_ADD_FAILED") },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerAdd(tt.answer);
      const { queryClient, wrapper } = queryWrapper();
      const invalidate = vi.spyOn(queryClient, "invalidateQueries");
      const { result } = renderHook(() => useAddVoiceMutation(), { wrapper });

      await act(async () => {
        await result.current.mutateAsync(request).catch(ignore);
      });

      expect(invalidate).toHaveBeenCalledWith({ queryKey: voiceKeys.all });
    });
  }
});
