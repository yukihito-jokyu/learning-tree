import { useCallback, useRef, useState } from "react";
import { showToast } from "@learning-tree/ui/components/toast";
import type {
  VoicePageResponse,
  VoiceSelection,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { ErrorText } from "../../error-messages";
import { errorCode, errorMessage } from "../../error-messages";
import { useTryVoiceMutation } from "../../queries/voice";
import { defaultCloneEngine, isCloneEngine } from "./use-voice-default";

// 試しに読ませる文（設計書の「試しに読む」は200文字まで）
export const trialText = "こんにちは。この声で、動画のナレーションを読み上げます。";

// 読ませている間に示す文。同じエンジンで前の作業があれば、local-tts が終わるまで待ってから作る
// （設計書の並行制御「local-ttsのエンジンのサーバー」）。待っているかは中核から分からないので、いつも添える
export const tryingText = "試しの文を読ませています。ほかの声を作っているときは、終わるまで待ちます。";

// 読ませている間の「聞く」「試しに聞く」の見た目。押せないボタンは aria-disabled にしてフォーカスを残すので、
// web/ui の Button の disabled と同じ薄さを aria-disabled に付ける（作成キューの並べ替えと同じ）
export const tryLockedClass = "aria-disabled:cursor-not-allowed aria-disabled:opacity-50";

export type VoiceTryOptions = {
  // 今の選び方（保存の間は送った値）
  selection: VoiceSelection;
  speakers: VoicePageResponse["voicevoxSpeakers"];
};

// 読ませた WAV を鳴らせなかったときの文（再生が断られた・WAV を読めなかった）
export const playFailedText: ErrorText = {
  title: "試しの文を鳴らせませんでした。",
  description: "もう一度押してください。続くときは、アプリを起動し直してください。",
};

// 試しに読めなかったときの文。local-tts の失敗（表にない誤り）は読めなかったことを示し、ほかはコードの文にする。
// 誤りの中身はログにだけ残る
function tryErrorText(error: unknown): ErrorText {
  if (errorCode(error) === "INTERNAL") {
    return {
      title: "試しの文を読めませんでした。",
      description: "エンジンの準備の状態を確かめてから、もう一度お試しください。",
    };
  }
  return errorMessage(error);
}

// 声の画面の「聞く」と「試しに聞く」の判断。試しの文を中核に読ませ（VoiceService.Try）、返った WAV を画面で鳴らす。
// 読ませている間は押したボタンを残し（ほかの「聞く」も押しても何もしない）、フォーカスを body に落とさない。
// 画面を閉じたら答えは捨てる（設計書の「試しに読む」の切断後の扱い）。mutate の手当ては閉じた後には呼ばれない
export function useVoiceTry({ selection, speakers }: VoiceTryOptions) {
  const mutation = useTryVoiceMutation();
  // 鳴らしている WAV。次の WAV を鳴らすときと画面を閉じるときに止める
  const player = useRef<HTMLAudioElement | null>(null);
  // 返った WAV を鳴らせなかった
  const [playFailed, setPlayFailed] = useState(false);
  // 読ませている選び方
  const sending = mutation.isPending ? mutation.variables.selection : null;

  const playerRef = useCallback(
    (_element: HTMLElement | null) => () => {
      player.current?.pause();
      player.current = null;
    },
    [],
  );

  // 前の WAV を止めてから鳴らす。鳴らせたときだけ知らせ、断られたら鳴らせなかったことを示す
  const play = async (wav: string, label: string) => {
    player.current?.pause();
    const audio = new Audio(`data:audio/wav;base64,${wav}`);
    player.current = audio;
    try {
      await audio.play();
      showToast({ message: `${label} で試しの文を読みました` });
    } catch {
      setPlayFailed(true);
    }
  };

  const send = (next: VoiceSelection, label: string) => {
    if (mutation.isPending) {
      return;
    }
    mutation.reset();
    setPlayFailed(false);
    mutation.mutate(
      { text: trialText, selection: next },
      {
        onSuccess: (res) => {
          void play(res.wav, label);
        },
      },
    );
  };

  // 読めなかった・鳴らせなかったときに示す文
  let errorText: ErrorText | null = playFailed ? playFailedText : null;
  if (mutation.error !== null) {
    errorText = tryErrorText(mutation.error);
  }

  return {
    // 録音から作った声の「聞く」。録音から作れるエンジンを選んでいればそのエンジンで、VOICEVOX なら既定のエンジンで読む
    // （「既定にする」と同じエンジン）
    tryVoice: (name: string) => {
      const engine = isCloneEngine(selection.engine) ? selection.engine : defaultCloneEngine;
      send({ ...selection, engine, voice: name }, name);
    },
    // VOICEVOX の「試しに聞く」。選んでいる話者で読む
    tryVoicevox: () => {
      const speaker = speakers?.find((s) => s.id === selection.speaker);
      const label = speaker === undefined ? `話者 ${selection.speaker}` : `${speaker.name}(${speaker.style})`;
      send({ ...selection, engine: "voicevox", voice: "" }, label);
    },
    // 読ませている録音から作った声の名前と、VOICEVOX の話者を読ませているか
    tryingVoice: sending !== null && sending.engine !== "voicevox" ? sending.voice : null,
    tryingVoicevox: sending?.engine === "voicevox",
    trying: sending !== null,
    // 声の画面の中身に付ける。画面を閉じて外れたら、鳴らしている WAV を止める（React 19 の ref のコールバックの後片付け）
    playerRef,
    tryErrorText: errorText,
  };
}
