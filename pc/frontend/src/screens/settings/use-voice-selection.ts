import { useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import { formatDate } from "@learning-tree/ui/lib/format";
import type {
  VoicePageResponse,
  VoiceSelection,
  VoicevoxSpeakerResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorMessage } from "../../error-messages";
import { useSaveVoiceMutation } from "../../queries/voice";
import { isCloneEngine, useVoiceDefault } from "./use-voice-default";

// 画面に出すエンジンの名前と説明。文はデザインの Voice.dc.html に合わせる（勧めるエンジンの「(おすすめ)」は use-voice-spec.ts で付ける）
const engineTexts = [
  { value: "voxcpm2", label: "VoxCPM2", description: "声がよく似ます。動かしている間はメモリを約14GB使います。" },
  { value: "omnivoice", label: "OmniVoice", description: "メモリの少ないPC向けです。約4GB使います。" },
  { value: "voicevox", label: "VOICEVOX", description: "用意されたキャラクターの声を使います。録音からは作れません。" },
] as const;

export type EngineStatus = { kind: "success" | "warning"; text: string };

// disabled は、このPCでは使えないエンジン（性能が足りない）。use-voice-spec.ts が決める
export type EngineOption = {
  value: string;
  label: string;
  description: string;
  status: EngineStatus;
  disabled?: boolean;
};

export type VoiceRow = { name: string; meta: string; transcript: string; isDefault: boolean };

export type SpeakerOption = { id: number; label: string };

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

// 選んでいる話者の、YouTube の説明に入れる表記と、非営利の目的だけで使えるキャラクターか。表記は中核が表記の表から作る
// （設計書の「VOICEVOX ENGINEの版と話者を読む」）。話者が VOICEVOX に無ければ表記を出さない
function creditOf(speaker: VoicevoxSpeakerResponse | undefined): { credit: string | null; nonCommercial: boolean } {
  return speaker === undefined
    ? { credit: null, nonCommercial: false }
    : { credit: speaker.credit, nonCommercial: speaker.nonCommercial };
}

// VOICEVOX へ移るときに送る話者。覚えている話者が ENGINE に無ければ一覧の先頭にし、VOICEVOX へ戻せなくならないようにする。
// ENGINE が答えないときは、覚えている話者のまま送る（中核は形だけを確かめて保存する）
function speakerForVoicevox(remembered: number, speakers: VoicePageResponse["voicevoxSpeakers"]): number {
  if (speakers === null || speakers.some((s) => s.id === remembered)) {
    return remembered;
  }
  return speakers.at(0)?.id ?? remembered;
}

// 声の画面の、使うエンジンと既定の声を選ぶ判断。選んだらそのまま保存し（VoiceService.Save）、保存できたら Toast で知らせる。
// 失敗したら記録の値に戻し、Banner に出す
export function useVoiceSelection(page: VoicePageResponse) {
  const mutation = useSaveVoiceMutation();
  // 保存の間は選んだ値を出す
  const selection: VoiceSelection = mutation.isPending ? mutation.variables.selection : page.selection;
  const speakers = page.voicevoxSpeakers;
  // 選んだ話者。default_voice はエンジンが VOICEVOX のときしか話者を持たないので、ほかのエンジンへ移って戻っても
  // 同じ話者に戻せるよう、画面を開いている間はここで覚えておく
  const [rememberedSpeaker, setRememberedSpeaker] = useState(page.selection.speaker);

  const save = (next: VoiceSelection, message: string) => {
    mutation.reset();
    mutation.mutate(
      { selection: next },
      {
        onSuccess: () => {
          showToast({ message });
        },
      },
    );
  };

  const pickEngine = (engine: string) => {
    if (engine === selection.engine) {
      return;
    }
    // 録音から作れるエンジンの間では声の名前を保ち、VOICEVOX との間を移るときは名前を外す。
    // VOICEVOX へ移るときは覚えている話者を送る
    const voice = isCloneEngine(engine) && isCloneEngine(selection.engine) ? selection.voice : "";
    // VOICEVOX から離れるときは、今の話者を覚え直す（開いたときの値が古い読み込みのものでも、今の話者に戻せるように）
    if (selection.engine === "voicevox") {
      setRememberedSpeaker(selection.speaker);
    }
    const speaker = engine === "voicevox" ? speakerForVoicevox(rememberedSpeaker, speakers) : selection.speaker;
    const label = engineTexts.find((e) => e.value === engine)?.label ?? engine;
    save({ ...selection, engine, voice, speaker }, `使うエンジンを ${label} にしました`);
  };

  const pickSpeaker = (id: number) => {
    const speaker = speakers?.find((s) => s.id === id);
    const label = speaker === undefined ? String(id) : `${speaker.name}(${speaker.style})`;
    setRememberedSpeaker(id);
    save({ ...selection, speaker: id }, `話者を ${label} にしました`);
  };

  const { makeDefault, sendingDefault, listRef, shownDefault } = useVoiceDefault({ page, selection, mutation });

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
    ...creditOf(chosenSpeaker),
    voices:
      page.voices === null
        ? null
        : page.voices.map((v): VoiceRow => ({
            name: v.name,
            meta: voiceMeta(v.seconds, v.createdAt),
            transcript: v.transcript,
            isDefault: isCloneEngine(shownDefault.engine) && shownDefault.voice === v.name,
          })),
    makeDefault,
    sendingDefault,
    listRef,
    bannerText: mutation.error === null ? null : errorMessage(mutation.error),
  };
}
