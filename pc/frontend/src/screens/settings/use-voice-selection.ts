import { useRef } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import { formatDate } from "@learning-tree/ui/lib/format";
import type {
  VoicePageResponse,
  VoiceSelection,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorMessage } from "../../error-messages";
import { useSaveVoiceMutation } from "../../queries/voice";

// 録音から声を作れるエンジン。この2つの間では声の名前を保つ（設計書の「声の画面で、使うエンジンと声を選び、試しに聞く」の2）
const cloneEngines = ["voxcpm2", "omnivoice"] as const;
// local-tts の既定のエンジン。VOICEVOX を選んでいるときに録音から作った声を既定にしたら、このエンジンで読む
const defaultCloneEngine = "voxcpm2";

// 画面に出すエンジンの名前と説明。文はデザインの Voice.dc.html に合わせる（勧めるエンジンの「(おすすめ)」は性能を調べる #47 で足す）
const engineTexts = [
  { value: "voxcpm2", label: "VoxCPM2", description: "声がよく似ます。動かしている間はメモリを約14GB使います。" },
  { value: "omnivoice", label: "OmniVoice", description: "メモリの少ないPC向けです。約4GB使います。" },
  { value: "voicevox", label: "VOICEVOX", description: "用意されたキャラクターの声を使います。録音からは作れません。" },
] as const;

export type EngineStatus = { kind: "success" | "warning"; text: string };

export type EngineOption = { value: string; label: string; description: string; status: EngineStatus };

export type VoiceRow = { name: string; meta: string; transcript: string; isDefault: boolean };

export type SpeakerOption = { id: number; label: string };

function isCloneEngine(engine: string): boolean {
  return cloneEngines.some((e) => e === engine);
}

// local-tts の doctor の状態から、エンジンの準備の状態を決める。VOICEVOX は VOICEVOX ENGINE が話者を答えたかで決める
function engineStatus(engine: string, page: VoicePageResponse): EngineStatus {
  if (engine === "voicevox") {
    return page.voicevoxSpeakers === null
      ? { kind: "warning", text: "起動していません" }
      : { kind: "success", text: "起動しています" };
  }
  if (page.engines === null) {
    return { kind: "warning", text: "local-tts を使えません" };
  }
  const found = page.engines.find((e) => e.engine === engine);
  if (found === undefined || !found.installed) {
    return { kind: "warning", text: "入っていません" };
  }
  if (!found.model) {
    return { kind: "warning", text: "モデルがありません" };
  }
  return { kind: "success", text: "準備できています" };
}

function voiceMeta(seconds: number, createdAt: number): string {
  // 長さは小数1桁までにする（10.08 は 10.1秒、10.0 は 10秒）
  const length = `${Number(seconds.toFixed(1))}秒`;
  return createdAt === 0 ? length : `${length}・${formatDate(createdAt)}に登録`;
}

// 声の画面の、使うエンジンと既定の声を選ぶ判断。選んだらそのまま保存し（VoiceService.Save）、保存できたら Toast で知らせる。
// 失敗したら記録の値に戻し、Banner に出す
export function useVoiceSelection(page: VoicePageResponse) {
  const mutation = useSaveVoiceMutation();
  // 保存の間は選んだ値を出す
  const selection: VoiceSelection = mutation.isPending ? mutation.variables.selection : page.selection;
  const speakers = page.voicevoxSpeakers;
  const list = useRef<HTMLUListElement>(null);

  const save = (next: VoiceSelection, message: string, afterSave?: () => void) => {
    mutation.reset();
    mutation.mutate(
      { selection: next },
      {
        onSuccess: () => {
          showToast({ message });
          afterSave?.();
        },
      },
    );
  };

  const pickEngine = (engine: string) => {
    if (engine === selection.engine) {
      return;
    }
    // 録音から作れるエンジンの間では声の名前を保ち、VOICEVOX との間を移るときは名前を外す（話者の ID は持ったままにする）
    const voice = isCloneEngine(engine) && isCloneEngine(selection.engine) ? selection.voice : "";
    const label = engineTexts.find((e) => e.value === engine)?.label ?? engine;
    save({ ...selection, engine, voice }, `使うエンジンを ${label} にしました`);
  };

  const pickSpeaker = (id: number) => {
    const speaker = speakers?.find((s) => s.id === id);
    const label = speaker === undefined ? String(id) : `${speaker.name}(${speaker.style})`;
    save({ ...selection, speaker: id }, `話者を ${label} にしました`);
  };

  const makeDefault = (name: string) => {
    const engine = isCloneEngine(selection.engine) ? selection.engine : defaultCloneEngine;
    // 読み直した一覧では押した「既定にする」が消えるので、一覧へフォーカスを移す
    save({ ...selection, engine, voice: name }, `既定の声を ${name} にしました`, () => {
      list.current?.focus();
    });
  };

  const speakerOptions: SpeakerOption[] | null =
    speakers === null ? null : speakers.map((s) => ({ id: s.id, label: `${s.name}(${s.style})` }));
  // 選んでいる話者が VOICEVOX に無いとき（まだ保存していない既定の話者など）も、選んでいる値を一覧に出す
  if (speakerOptions !== null && !speakerOptions.some((s) => s.id === selection.speaker)) {
    speakerOptions.unshift({ id: selection.speaker, label: `話者 ${selection.speaker}(VOICEVOX にありません)` });
  }
  const chosenSpeaker = speakers?.find((s) => s.id === selection.speaker);

  return {
    selection,
    engineOptions: engineTexts.map((e): EngineOption => ({
      value: e.value,
      label: e.label,
      description: e.description,
      status: engineStatus(e.value, page),
    })),
    pickEngine,
    speakerOptions,
    pickSpeaker,
    // YouTube の説明に入れる表記（設計書の判断「VOICEVOXは…」）。話者が VOICEVOX に無ければ出さない
    credit: chosenSpeaker === undefined ? null : `VOICEVOX:${chosenSpeaker.name}`,
    voices:
      page.voices === null
        ? null
        : page.voices.map((v): VoiceRow => ({
            name: v.name,
            meta: voiceMeta(v.seconds, v.createdAt),
            transcript: v.transcript,
            isDefault: isCloneEngine(selection.engine) && selection.voice === v.name,
          })),
    makeDefault,
    listRef: list,
    bannerText: mutation.error === null ? null : errorMessage(mutation.error),
  };
}
