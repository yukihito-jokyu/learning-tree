// drive.ts の台本の見本。左のメニューから設定の画面を開き、画面を settings.png に撮って、作業フォルダの値を記録に残す
import type { StepTools } from "./drive.ts";

const openWaitMs = 2500;

export async function steps({ click, ev, shot, sleep, log }: StepTools): Promise<void> {
  log.push(["CLICK", await click("設定")]);
  await sleep(openWaitMs);
  await shot("settings.png");
  log.push([
    "作業フォルダ",
    await ev(`[...document.querySelectorAll("input")].map((i) => i.value).find((v) => v.startsWith("/")) ?? ""`),
  ]);
}
