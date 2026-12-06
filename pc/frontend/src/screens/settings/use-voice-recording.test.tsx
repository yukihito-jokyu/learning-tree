import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ErrorText } from "../../error-messages";
import { codeMessage } from "../../error-messages";
import { recordAs, recorded, recorders } from "./media-recorder-fake";
import { answerCheck, denyMic, holdCheck, recordingError, sent, streams } from "./voice-recording-fakes";
import { button, renderProbe, shown, stubRecording, unstubRecording } from "./voice-recording-test-kit";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./voice-recording-fakes")).fakeVoiceService,
}));

// 録り始めてから経過を見るまでの時間と、そこから自動で止まる（29.8秒）までの残り（ミリ秒）
const firstWaitMs = 3000;
const restWaitMs = 26_800;
// 中核が測った長さ。5秒に足りないものと、30秒を超えるもの
const shortSeconds = 3.24;
const longSeconds = 42;
// 境目のすぐ外の長さ（5秒のすぐ下・30秒のすぐ上）と、小数1桁ちょうどの30秒超え
const justUnderMin = 4.97;
const justOverMax = 30.03;
const tenthOverMax = 30.1;

beforeEach(stubRecording);
afterEach(unstubRecording);

// 「録音する」を押して、録り始めるまで待つ
async function beginRecording() {
  fireEvent.click(button("録音する"));
  await waitFor(() => {
    expect(shown()).toEqual({ kind: "recording", elapsed: 0 });
  });
}

describe("useVoiceRecording のマイクの録音", () => {
  it("止めると、録った形の拡張子で中核に確かめさせ、長さを示して「聞く」へ移す", async () => {
    recordAs("audio/webm;codecs=opus");
    answerCheck({ seconds: 12.3 });
    renderProbe();

    await beginRecording();
    fireEvent.click(button("止める"));

    await waitFor(() => {
      expect(shown()).toEqual({ kind: "ready", seconds: 12.3, size: recorded.length });
    });
    expect(sent).toEqual([{ recording: btoa(recorded), ext: "webm" }]);
    expect(document.activeElement).toBe(button("聞く"));
    expect(streams[0]?.track.stopped).toBe(true);
  });

  it("確かめている間は止めるを押しても送り直さず、答えが来たら「聞く」へ移す", async () => {
    const release = holdCheck({ seconds: 8 });
    renderProbe();

    await beginRecording();
    button("止める").focus();
    fireEvent.click(button("止める"));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(shown()).toEqual({ kind: "checking", source: "mic", elapsed: 0 });
    fireEvent.click(button("止める"));
    fireEvent.click(button("録音する"));
    expect(document.activeElement).toBe(button("止める"));

    await act(async () => {
      release();
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(document.activeElement).toBe(button("聞く"));
    });
    expect(sent).toHaveLength(1);
    expect(recorders).toHaveLength(1);
  });

  it("1秒ごとに経過を進め、30秒の少し前で自動で止めて確かめる", async () => {
    vi.useFakeTimers({ toFake: ["setInterval", "setTimeout", "clearInterval", "clearTimeout", "Date"] });
    answerCheck({ seconds: 29.8 });
    renderProbe();

    fireEvent.click(button("録音する"));
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    await act(async () => {
      await vi.advanceTimersByTimeAsync(firstWaitMs);
    });
    expect(shown()).toEqual({ kind: "recording", elapsed: 3 });

    await act(async () => {
      await vi.advanceTimersByTimeAsync(restWaitMs);
    });
    vi.useRealTimers();
    await waitFor(() => {
      expect(shown()).toEqual({ kind: "ready", seconds: 29.8, size: recorded.length });
    });
    expect(recorders[0]?.state).toBe("inactive");
    expect(sent).toHaveLength(1);
  });

  it("マイクを使えなければ、ファイルを選ぶよう示して「録り直す」へ移す", async () => {
    denyMic();
    renderProbe();

    fireEvent.click(button("録音する"));

    await waitFor(() => {
      expect(shown()).toEqual({
        kind: "rejected",
        text: {
          title: "マイクを使えませんでした。",
          description: "マイクを使う許可とつながりを確かめるか、「ファイルを選ぶ」で音声のファイルを選んでください。",
        },
      });
    });
    expect(document.activeElement).toBe(button("録り直す"));
    expect(sent).toEqual([]);
  });

  it("録音中に画面を閉じたら、マイクを放して中核に送らない", async () => {
    const view = renderProbe();

    await beginRecording();
    view.unmount();

    expect(streams[0]?.track.stopped).toBe(true);
    expect(recorders[0]?.state).toBe("inactive");
    await Promise.resolve();
    expect(sent).toEqual([]);
  });
});

describe("useVoiceRecording の断られたとき", () => {
  const cases: Array<{ name: string; error: Error; byFile: boolean; want: ErrorText }> = [
    {
      name: "マイクの録音が5秒に足りなければ、測った長さと話してから止めることを示す",
      error: recordingError("VOICE_INVALID_RECORDING", shortSeconds),
      byFile: false,
      want: { title: "録音が 3.2 秒でした。", description: "5 秒以上話してから止めてください。" },
    },
    {
      name: "ファイルが30秒を超えたら、測った長さと受ける長さを示す",
      error: recordingError("VOICE_INVALID_RECORDING", longSeconds),
      byFile: true,
      want: { title: "録音が 42.0 秒でした。", description: "5 秒以上 30 秒以下の録音にしてください。" },
    },
    {
      name: "5秒のすぐ下は切り捨て、範囲の中の 5.0 に見せない",
      error: recordingError("VOICE_INVALID_RECORDING", justUnderMin),
      byFile: false,
      want: { title: "録音が 4.9 秒でした。", description: "5 秒以上話してから止めてください。" },
    },
    {
      name: "30秒のすぐ上は切り上げ、範囲の中の 30.0 に見せない",
      error: recordingError("VOICE_INVALID_RECORDING", justOverMax),
      byFile: true,
      want: { title: "録音が 30.1 秒でした。", description: "5 秒以上 30 秒以下の録音にしてください。" },
    },
    {
      name: "小数1桁ちょうどの長さは、誤差で隣の数にしない",
      error: recordingError("VOICE_INVALID_RECORDING", tenthOverMax),
      byFile: true,
      want: { title: "録音が 30.1 秒でした。", description: "5 秒以上 30 秒以下の録音にしてください。" },
    },
    {
      name: "変換できなかった録音は、録音を使えないことを示す",
      error: recordingError("VOICE_INVALID_RECORDING"),
      byFile: true,
      want: codeMessage("VOICE_INVALID_RECORDING"),
    },
    {
      name: "FFmpeg が無ければ、入れるよう示す",
      error: recordingError("FFMPEG_NOT_READY"),
      byFile: false,
      want: codeMessage("FFMPEG_NOT_READY"),
    },
    {
      name: "表にない誤りは、確かめられなかったことを示す",
      error: recordingError("INTERNAL"),
      byFile: true,
      want: { title: "録音を確かめられませんでした。", description: "もう一度お試しください。" },
    },
  ];

  for (const tt of cases) {
    it(tt.name, async () => {
      answerCheck(tt.error);
      renderProbe();

      if (tt.byFile) {
        await userEvent.upload(screen.getByLabelText("ファイル"), new File(["voice"], "voice.wav"));
      } else {
        await beginRecording();
        fireEvent.click(button("止める"));
      }

      await waitFor(() => {
        expect(shown()).toEqual({ kind: "rejected", text: tt.want });
      });
      expect(document.activeElement).toBe(button("録り直す"));
    });
  }
});
