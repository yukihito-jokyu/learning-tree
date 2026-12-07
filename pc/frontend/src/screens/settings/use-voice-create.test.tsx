import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { shownToasts, voicePage } from "./settings-fakes";
import {
  added,
  answerAdd,
  answerCheck,
  answerSave,
  audios,
  holdAdd,
  recordingError,
  saved,
} from "./voice-recording-fakes";
import { button, renderPanel, stubRecording, unstubRecording } from "./voice-recording-test-kit";

vi.mock("../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails", async () => ({
  VoiceService: (await import("./voice-recording-fakes")).fakeVoiceService,
}));
vi.mock("@learning-tree/ui/components/toast", async () => ({
  showToast: (await import("./settings-fakes")).fakeShowToast,
}));

// 中核が測った、5秒に足りない長さ
const shortSeconds = 3.2;
// 中核が返す確認の文（WAV の頭の4バイト）
const sample = btoa("RIFF");
const created = { name: "my-voice-2", seconds: 12, engine: "voxcpm2", sample };

beforeEach(() => {
  stubRecording();
  shownToasts.length = 0;
});
afterEach(unstubRecording);

function focusedText(): string | null {
  const el = document.activeElement;
  if (el instanceof HTMLInputElement) {
    return el.labels?.[0]?.textContent ?? null;
  }
  return el instanceof HTMLElement && el !== document.body ? (el.textContent?.trim() ?? null) : null;
}

// ファイルを選んで、確かめた録音にする
async function chooseRecording() {
  answerCheck({ seconds: 12 });
  const input = document.querySelector('input[type="file"]');
  if (!(input instanceof HTMLInputElement)) {
    throw new TypeError("ファイルの欄がありません");
  }
  fireEvent.change(input, { target: { files: [new File(["voice"], "voice.wav")] } });
  await waitFor(() => {
    expect(button("聞く")).toBeTruthy();
  });
}

// 話した内容・声の名前・同意を入れる
function fillForm(name = "my-voice-2") {
  fireEvent.click(button("この文を「話した内容」に入れる"));
  fireEvent.change(screen.getByLabelText("声の名前"), { target: { value: name } });
  fireEvent.click(screen.getByRole("checkbox"));
}

async function submit() {
  await act(async () => {
    fireEvent.click(button("声を作る"));
    await Promise.resolve();
  });
}

describe("useVoiceCreate", () => {
  it("そろうまでは押せず、足りないものを示す", async () => {
    renderPanel();

    expect(screen.getByText("あと 録音・話した内容・声の名前・許可の確認 が要ります")).toBeTruthy();
    expect(button("声を作る").hasAttribute("disabled")).toBe(true);

    await chooseRecording();
    fillForm();

    expect(screen.getByText("約1分かかります")).toBeTruthy();
    expect(button("声を作る").hasAttribute("disabled")).toBe(false);
  });

  const nameCases = [
    { name: "形の違う名前", value: "わたし" },
    { name: "一覧にある名前", value: "my-voice" },
  ];
  for (const tt of nameCases) {
    it(`${tt.name}は欄の下に示し、押せなくする`, async () => {
      renderPanel();
      await chooseRecording();
      fillForm(tt.value);

      expect(screen.getByText("英数字・-・_ で 40 文字までの、まだ無い名前にしてください。")).toBeTruthy();
      expect(screen.getByText("あと 声の名前 が要ります")).toBeTruthy();
    });
  }

  it("送って、作っている間はそれを示し、作り終えたら「確認の文を聞く」へ移す", async () => {
    const release = holdAdd(created);
    renderPanel();
    await chooseRecording();
    fillForm();

    await submit();

    expect(screen.getByText("声「my-voice-2」を作っています")).toBeTruthy();
    expect(document.activeElement?.tagName).toBe("OUTPUT");
    await waitFor(() => {
      expect(added).toEqual([
        {
          name: "my-voice-2",
          transcript: expect.stringContaining("今日は新しいプロジェクト") as unknown,
          recording: btoa("voice"),
          ext: "wav",
          consent: true,
        },
      ]);
    });

    await act(async () => {
      release();
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(screen.getByText("声「my-voice-2」を作りました")).toBeTruthy();
    });
    expect(focusedText()).toBe("確認の文を聞く");

    fireEvent.click(button("確認の文を聞く"));
    expect(audios.at(-1)?.played).toBe(true);
  });
});

describe("useVoiceCreate の失敗", () => {
  const failCases: Array<{ name: string; error: Error; title: string; focus: string }> = [
    {
      name: "声を作れなかったら、日本語の文と次にすることを出し、local-tts の出力は出さない",
      error: recordingError("VOICE_ADD_FAILED", undefined, "engine not installed"),
      title: "声を作れませんでした。",
      focus: "声を作る",
    },
    {
      name: "録音を断られたら、録音を確かめたときと同じ文を出す",
      error: recordingError("VOICE_INVALID_RECORDING", shortSeconds),
      title: "録音が 3.2 秒でした。",
      focus: "声を作る",
    },
    {
      name: "FFmpeg を使えなければ、録音を確かめたときと同じ文を出す",
      error: recordingError("FFMPEG_NOT_READY"),
      title: "録音を確かめる FFmpeg を使えません。",
      focus: "声を作る",
    },
    {
      name: "ほかの声を登録していたら、それを示す",
      error: recordingError("STATE_CONFLICT"),
      title: "ほかの声を登録しています。",
      focus: "声を作る",
    },
  ];
  for (const tt of failCases) {
    it(`${tt.name}。入力は残す`, async () => {
      answerAdd(tt.error);
      renderPanel();
      await chooseRecording();
      fillForm();

      await submit();

      await waitFor(() => {
        expect(screen.getByText(tt.title)).toBeTruthy();
      });
      if (tt.name.startsWith("声を作れなかったら")) {
        expect(screen.getByText(/「使うエンジン」の準備の状態を確かめてから/u)).toBeTruthy();
        expect(screen.queryByText(/engine not installed/u)).toBeNull();
      }
      expect(screen.getByLabelText<HTMLInputElement>("声の名前").value).toBe("my-voice-2");
      expect(screen.getByRole<HTMLInputElement>("checkbox").checked).toBe(true);
      expect(focusedText()).toBe(tt.focus);
    });
  }
});

describe("useVoiceCreate の断られたときと作った後", () => {
  it("中核が名前を断ったら、欄の下に示して名前の欄へ移す", async () => {
    answerAdd(recordingError("VOICE_REGISTRATION_INVALID_NAME"));
    renderPanel();
    await chooseRecording();
    fillForm();

    await submit();

    await waitFor(() => {
      expect(screen.getByText("英数字・-・_ で 40 文字までの、まだ無い名前にしてください。")).toBeTruthy();
    });
    expect(focusedText()).toBe("声の名前");
    expect(button("声を作る").hasAttribute("disabled")).toBe(true);
  });

  it("「既定の声にする」は作った声を保存し、知らせる", async () => {
    answerAdd(created);
    answerSave({});
    renderPanel(voicePage());
    await chooseRecording();
    fillForm();
    await submit();
    await waitFor(() => {
      expect(button("既定の声にする")).toBeTruthy();
    });

    await act(async () => {
      fireEvent.click(button("既定の声にする"));
      await Promise.resolve();
    });

    await waitFor(() => {
      expect(shownToasts).toEqual(["既定の声を my-voice-2 にしました"]);
    });
    expect(saved).toEqual([
      { selection: expect.objectContaining({ engine: "omnivoice", voice: "my-voice-2" }) as unknown },
    ]);
  });

  it("「別の声を作る」は入力と録音を初めに戻し、「録音する」へ移す", async () => {
    answerAdd(created);
    renderPanel();
    await chooseRecording();
    fillForm();
    await submit();
    await waitFor(() => {
      expect(button("別の声を作る")).toBeTruthy();
    });

    fireEvent.click(button("別の声を作る"));

    expect(focusedText()).toBe("録音する");
    expect(screen.getByLabelText<HTMLInputElement>("声の名前").value).toBe("");
    expect(screen.getByText("あと 録音・話した内容・声の名前・許可の確認 が要ります")).toBeTruthy();
  });
});
