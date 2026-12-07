import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { vi } from "vitest";
import { createElement } from "react";
import { RecordingProbe } from "./voice-recording-probe";
import { VoiceCreatePanel } from "./voice-create-panel";
import { FakeMediaRecorder } from "./media-recorder-fake";
import { FakeAudio, fakeMediaDevices, fakeUrl, resetRecordingFakes } from "./voice-recording-fakes";
import { voicePage } from "./settings-fakes";

// 声の画面の録音のフックのテストで共通に使う、フックを置いた部品の描き方と、ブラウザーの仕組みの差し替えの付け外し

// 各テストの前に、差し替えを空にしてブラウザーの仕組みと入れ替える
export function stubRecording() {
  resetRecordingFakes();
  vi.stubGlobal("MediaRecorder", FakeMediaRecorder);
  vi.stubGlobal("Audio", FakeAudio);
  vi.stubGlobal("navigator", { mediaDevices: fakeMediaDevices });
  vi.spyOn(URL, "createObjectURL").mockImplementation(fakeUrl.createObjectURL);
  vi.spyOn(URL, "revokeObjectURL").mockImplementation(fakeUrl.revokeObjectURL);
}

export function unstubRecording() {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
}

export function renderProbe() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(createElement(QueryClientProvider, { client }, createElement(RecordingProbe)));
}

// 画面と同じ部品を描く。状態ごとに描くボタンが替わるので、フォーカスが body に落ちないかを確かめられる
export function renderPanel(page = voicePage()) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(createElement(QueryClientProvider, { client }, createElement(VoiceCreatePanel, { page })));
}

export function shown(): unknown {
  return JSON.parse(screen.getByRole("status", { name: "状態" }).textContent ?? "null");
}

export function button(name: string): HTMLElement {
  return screen.getByRole("button", { name });
}
