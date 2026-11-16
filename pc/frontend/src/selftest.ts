// 基盤の検証の自己試験（LT_SELFTEST=voice で起動したときだけ動く）。
// WebAudio の音を MediaRecorder で 6 秒録り（マイクは使わない）、中核で WAV にして長さを測り、
// 試しの読み上げの WAV を受け取る。結果は中核のログに残す。
import { CoreService, VoiceService } from "../bindings/learningtree/pc";

const report = (k: string, v: unknown) => CoreService.Report(k, typeof v === "string" ? v : JSON.stringify(v));

async function recordTone(seconds: number): Promise<Blob> {
  const ctx = new AudioContext();
  await ctx.resume(); // 利用者の操作なしで作った AudioContext は止まった状態で始まる
  const osc = ctx.createOscillator();
  const dst = ctx.createMediaStreamDestination();
  osc.connect(dst);
  osc.start();
  await new Promise((ok) => setTimeout(ok, 300));
  const state = ctx.state;
  const r = new MediaRecorder(dst.stream);
  const chunks: Blob[] = [];
  r.addEventListener("dataavailable", (e) => chunks.push(e.data));
  const done = new Promise<void>((ok) => r.addEventListener("stop", () => ok()));
  r.start();
  await new Promise((ok) => setTimeout(ok, seconds * 1000));
  r.stop();
  await done;
  osc.stop();
  await ctx.close();
  await report("audioContext", state);
  return new Blob(chunks, { type: r.mimeType });
}

async function b64(b: Blob): Promise<string> {
  const buf = new Uint8Array(await b.arrayBuffer());
  let s = "";
  for (let i = 0; i < buf.length; i += 0x8000) s += String.fromCharCode(...buf.subarray(i, i + 0x8000));
  return btoa(s);
}

export async function runSelfTest() {
  const name = await CoreService.SelfTest();
  if (name !== "voice") return;
  try {
    await report("env", {
      mediaRecorder: typeof MediaRecorder,
      getUserMedia: typeof navigator.mediaDevices?.getUserMedia,
      ua: navigator.userAgent,
    });
    const page = await VoiceService.Page();
    await report("page", {
      rec: page.recommended,
      sel: page.selection,
      voices: page.voices?.length,
      error: page.error,
    });
    const blob = await recordTone(6);
    const ext = blob.type.includes("mp4") ? "mp4" : blob.type.includes("webm") ? "webm" : "wav";
    await report("recorded", { type: blob.type, bytes: blob.size, ext });
    const sec = await VoiceService.CheckRecording(await b64(blob), ext);
    await report("checkRecording", { seconds: sec });
    try {
      await VoiceService.CheckRecording(await b64(await recordTone(2)), ext);
      await report("tooShort", "FAIL: 2 秒の録音が通った");
    } catch (e) {
      await report("tooShort", "ok: " + String(e));
    }
    const wav = await VoiceService.Try("こんにちは。画面からの試しの読み上げです。", page.selection);
    const bytes = wav ? atob(wav).length : 0;
    await report("try", { wavBytes: bytes, riff: wav ? atob(wav).slice(0, 4) : "" });
    await report("done", "ok");
  } catch (e) {
    await report("error", String(e));
  }
}
