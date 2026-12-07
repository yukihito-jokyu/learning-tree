import type { RecordingState } from "./use-voice-recording";
import { useVoiceRecording } from "./use-voice-recording";

// 声の画面の録音のフックのテストで使う、フックを置くだけの部品

// 状態のうち、使う側から見えるもの（録音そのものは大きさだけ）
function visible(state: RecordingState) {
  return state.kind === "ready" ? { kind: state.kind, seconds: state.seconds, size: state.audio.size } : state;
}

// フックを呼び、画面と同じ押し場所と、今の状態を文で置くだけの部品
export function RecordingProbe() {
  const {
    state,
    startRecording,
    stopRecording,
    pickFile,
    fileChosen,
    play,
    reset,
    sectionRef,
    recordButtonRef,
    playButtonRef,
    retryButtonRef,
    fileInputRef,
  } = useVoiceRecording();
  return (
    <div ref={sectionRef}>
      <output aria-label="状態">{JSON.stringify(visible(state))}</output>
      <button ref={recordButtonRef} type="button" onClick={startRecording}>
        録音する
      </button>
      <button type="button" onClick={stopRecording}>
        止める
      </button>
      <button type="button" onClick={pickFile}>
        ファイルを選ぶ
      </button>
      <button ref={playButtonRef} type="button" onClick={play}>
        聞く
      </button>
      <button ref={retryButtonRef} type="button" onClick={reset}>
        録り直す
      </button>
      <input ref={fileInputRef} type="file" aria-label="ファイル" onChange={fileChosen} />
    </div>
  );
}
