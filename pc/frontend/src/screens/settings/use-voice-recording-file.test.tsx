import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answerCheck, audios, revokedUrls, sent } from "./voice-recording-fakes";
import { button, renderProbe, shown, stubRecording, unstubRecording } from "./voice-recording-test-kit";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./voice-recording-fakes")).fakeVoiceService,
}));

// 20MiB を1バイト超える大きさ
const tooLarge = 20_971_521;

beforeEach(stubRecording);
afterEach(unstubRecording);

describe("useVoiceRecording のファイル", () => {
  const cases: Array<{ name: string; file: File; wantSent: unknown[]; wantKind: string }> = [
    {
      name: "拡張子を小文字にして中核に確かめさせる",
      file: new File(["voice"], "My Voice.M4A"),
      wantSent: [{ recording: btoa("voice"), ext: "m4a" }],
      wantKind: "ready",
    },
    {
      name: "受けない拡張子は、送らずに断る",
      file: new File(["voice"], "voice.flac"),
      wantSent: [],
      wantKind: "rejected",
    },
    {
      name: "拡張子の無いファイルは、送らずに断る",
      file: new File(["voice"], "voice"),
      wantSent: [],
      wantKind: "rejected",
    },
    { name: "空のファイルは、送らずに断る", file: new File([], "voice.wav"), wantSent: [], wantKind: "rejected" },
    {
      name: "20MiBを超えるファイルは、送らずに断る",
      file: new File([new Uint8Array(tooLarge)], "voice.wav"),
      wantSent: [],
      wantKind: "rejected",
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerCheck({ seconds: 10 });
      renderProbe();

      await userEvent.upload(screen.getByLabelText("ファイル"), tt.file);

      await waitFor(() => {
        expect(shown()).toMatchObject({ kind: tt.wantKind });
      });
      expect(sent).toEqual(tt.wantSent);
    });
  }
});

describe("useVoiceRecording の聞くと録り直す", () => {
  it("「聞く」で確かめた録音を鳴らし、もう一度押したら前の音を止めて URL を放す", async () => {
    answerCheck({ seconds: 10 });
    renderProbe();
    await userEvent.upload(screen.getByLabelText("ファイル"), new File(["voice"], "voice.mp3"));
    await waitFor(() => {
      expect(document.activeElement).toBe(button("聞く"));
    });

    fireEvent.click(button("聞く"));
    fireEvent.click(button("聞く"));

    expect(audios.map((a) => [a.src, a.played, a.paused])).toEqual([
      ["blob:recording-1", true, true],
      ["blob:recording-2", true, false],
    ]);
    expect(revokedUrls).toEqual(["blob:recording-1"]);
  });

  it("「録り直す」で初めに戻し、鳴らしている音を止めて「録音する」へ移す", async () => {
    answerCheck({ seconds: 10 });
    renderProbe();
    await userEvent.upload(screen.getByLabelText("ファイル"), new File(["voice"], "voice.mp3"));
    await waitFor(() => {
      expect(document.activeElement).toBe(button("聞く"));
    });
    fireEvent.click(button("聞く"));

    fireEvent.click(button("録り直す"));

    expect(shown()).toEqual({ kind: "idle" });
    expect(document.activeElement).toBe(button("録音する"));
    expect(audios[0]?.paused).toBe(true);
  });
});
