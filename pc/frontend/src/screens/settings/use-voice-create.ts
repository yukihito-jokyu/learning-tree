import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { ErrorText } from "../../error-messages";
import { codeMessage, errorCode, errorReason } from "../../error-messages";
import { useAddVoiceMutation, useSaveVoiceMutation } from "../../queries/voice";
import { isCloneEngine } from "./use-voice-default";
import type { RecordingState } from "./use-voice-recording";
import { rejectedText, toBase64 } from "./use-voice-recording";

// 読み上げる文の例（デザインの Voice.dc.html）
export const sampleText =
  "今日は新しいプロジェクトの進め方についてお話しします。まず現状の課題を整理して、そのあとで具体的な手順を三つご紹介します。";
// 声の名前の形（英数字・-・_の1〜40文字。設計書の「設定 › 声」の入力検査）
const namePattern = /^[A-Za-z0-9_-]{1,40}$/u;
// 録音を断られたときのコード。録音を確かめたときと同じ文にする
const recordingCodes = new Set(["VOICE_INVALID_RECORDING", "VOICE_INVALID_EXT", "FFMPEG_NOT_READY"]);

// ほかの登録が registering のとき（STATE_CONFLICT）の文（設計書の確認条件「2つの画面の操作からほぼ同時に声を登録する」）
const busyText: ErrorText = {
  title: "ほかの声を登録しています。",
  description: "終わってから、もう一度お試しください。",
};
const failedText: ErrorText = { title: "声を作れませんでした。", description: "もう一度お試しください。" };

// 声を作る流れの状態。作っている間は送った名前を、作り終えたら確認の文とそのエンジンを持つ
export type CreateState =
  | { kind: "form" }
  | { kind: "creating"; name: string }
  | { kind: "created"; name: string; engine: string; sample: Blob };

export type VoiceCreateOptions = {
  page: VoicePageResponse;
  // 録音の区画の今の状態。確かめた録音（ready）があるときだけ送れる
  recording: RecordingState;
  // 確認の文を鳴らす（録音と同じ鳴らし方）
  playSample: (sample: Blob) => void;
  // 「別の声を作る」で録音も初めに戻す（「録音する」へフォーカスを移す）
  resetRecording: () => void;
};

// 声の登録で断られたときに Banner に出す文。名前の誤りは欄の下に出すので null にする
function bannerOf(error: unknown, source: "mic" | "file"): ErrorText | null {
  const code = errorCode(error);
  if (code === "VOICE_REGISTRATION_INVALID_NAME") {
    return null;
  }
  if (code === "VOICE_ADD_FAILED") {
    return { title: codeMessage(code).title, description: errorReason(error) ?? codeMessage(code).description };
  }
  if (code === "STATE_CONFLICT") {
    return busyText;
  }
  if (code !== undefined && recordingCodes.has(code)) {
    return rejectedText(error, source);
  }
  return code === undefined || code === "INTERNAL" ? failedText : codeMessage(code);
}

// base64 の WAV を、鳴らせる Blob にする
function wavBlob(base64: string): Blob {
  const bytes = Uint8Array.from(atob(base64), (c) => c.codePointAt(0) ?? 0);
  return new Blob([bytes], { type: "audio/wav" });
}

// 足りないもの（設計書の「設定 › 声」の入力検査の「あと 録音・話した内容・声の名前・許可の確認 が要ります」）
function missingOf(fields: { recording: RecordingState; transcript: string; nameOk: boolean; consent: boolean }) {
  const missing: string[] = [];
  if (fields.recording.kind !== "ready") {
    missing.push("録音");
  }
  if (fields.transcript.trim() === "") {
    missing.push("話した内容");
  }
  if (!fields.nameOk) {
    missing.push("声の名前");
  }
  if (!fields.consent) {
    missing.push("許可の確認");
  }
  return missing;
}

// 話した内容・声の名前・同意の入力と、中核が断った名前。「別の声を作る」で初めに戻す
function useCreateFields() {
  const [transcript, setTranscript] = useState("");
  const [name, setName] = useState("");
  const [consent, setConsent] = useState(false);
  // 中核が返した、送った名前の誤り（名前を変えるまで出す）
  const [nameRefused, setNameRefused] = useState<string | null>(null);
  const inputs = {
    transcript,
    changeTranscript: setTranscript,
    // 「この文を『話した内容』に入れる」
    fillSample: () => {
      setTranscript(sampleText);
    },
    name,
    changeName: (value: string) => {
      setName(value);
      setNameRefused(null);
    },
    consent,
    toggleConsent: () => {
      setConsent((c) => !c);
    },
  };
  return {
    inputs,
    nameRefused,
    refuseName: setNameRefused,
    clear: () => {
      setTranscript("");
      setName("");
      setConsent(false);
      setNameRefused(null);
    },
  };
}

// 声の画面の「録音から声を作る」の、話した内容・声の名前・同意と「声を作る」の判断（設計書の「声を登録する（VoiceService.Add）」）。
// 録音・話した内容・正しい名前・同意がそろったときだけ送り、作っている間は入力を隠して作っていることを示す。終わったら「確認の文を聞く」へ
// フォーカスを移し、失敗したら入力を残して理由を示す（名前の誤りは名前の欄の下、ほかは Banner）。画面を閉じた後に届いた答えは捨てる
export function useVoiceCreate({ page, recording, playSample, resetRecording }: VoiceCreateOptions) {
  const mutation = useAddVoiceMutation();
  const save = useSaveVoiceMutation();
  const [state, setState] = useState<CreateState>({ kind: "form" });
  const fields = useCreateFields();
  const { transcript, name, consent } = fields.inputs;
  const { nameRefused } = fields;
  const [banner, setBanner] = useState<ErrorText | null>(null);
  const statusRef = useRef<HTMLOutputElement>(null);
  const sampleButtonRef = useRef<HTMLButtonElement>(null);
  const nameInputRef = useRef<HTMLInputElement>(null);
  const createButtonRef = useRef<HTMLButtonElement>(null);
  // 区画が画面にある間だけ true。閉じた後に届いた答えは捨てる
  const mounted = useRef(false);

  const taken = page.voices?.some((v) => v.name === name) ?? false;
  const nameOk = namePattern.test(name) && !taken && nameRefused !== name;
  const missing = missingOf({ recording, transcript, nameOk, consent });
  // 名前を入れた後に形が違うか既にあるときは、欄の下に出す
  const nameError = name !== "" && !nameOk ? codeMessage("VOICE_REGISTRATION_INVALID_NAME") : null;

  // 描き終えてから focus へフォーカスを移す
  const show = (next: () => void, focus: { current: HTMLElement | null }) => {
    if (!mounted.current) {
      return;
    }
    flushSync(next);
    focus.current?.focus();
  };

  const submit = async () => {
    if (missing.length > 0 || recording.kind !== "ready" || state.kind !== "form") {
      return;
    }
    const sent = name;
    show(() => {
      setBanner(null);
      setState({ kind: "creating", name: sent });
    }, statusRef);
    try {
      const res = await mutation.mutateAsync({
        name: sent,
        transcript,
        recording: await toBase64(recording.audio),
        ext: recording.ext,
        consent,
      });
      show(() => {
        setState({ kind: "created", name: res.name, engine: res.engine, sample: wavBlob(res.sample) });
      }, sampleButtonRef);
    } catch (error) {
      const text = bannerOf(error, recording.source);
      show(
        () => {
          setState({ kind: "form" });
          setBanner(text);
          if (text === null) {
            fields.refuseName(sent);
          }
        },
        text === null ? nameInputRef : createButtonRef,
      );
    }
  };

  const makeDefault = async () => {
    if (state.kind !== "created" || save.isPending) {
      return;
    }
    const engine = isCloneEngine(page.selection.engine) ? page.selection.engine : state.engine;
    setBanner(null);
    try {
      await save.mutateAsync({ selection: { ...page.selection, engine, voice: state.name } });
      showToast({ message: `既定の声を ${state.name} にしました` });
    } catch (error) {
      setBanner(bannerOf(error, "file"));
    }
  };

  return {
    state,
    ...fields.inputs,
    nameError,
    canCreate: missing.length === 0,
    hint: missing.length > 0 ? `あと ${missing.join("・")} が要ります` : "約1分かかります",
    banner,
    create: () => {
      void submit();
    },
    // 「確認の文を聞く」
    playSample: () => {
      if (state.kind === "created") {
        playSample(state.sample);
      }
    },
    // 「既定の声にする」
    makeDefault: () => {
      void makeDefault();
    },
    savingDefault: save.isPending,
    // 「別の声を作る」。入力と録音を初めに戻す
    again: () => {
      flushSync(() => {
        setState({ kind: "form" });
        fields.clear();
        setBanner(null);
      });
      resetRecording();
    },
    // 区画に付ける。外れたら、届いた答えを捨てる（React 19 の ref のコールバックの後片付け）
    mountedRef: (_element: HTMLElement | null) => {
      mounted.current = true;
      return () => {
        mounted.current = false;
      };
    },
    statusRef,
    sampleButtonRef,
    nameInputRef,
    createButtonRef,
  };
}
