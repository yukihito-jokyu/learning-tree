import type { ChangeEvent, Ref } from "react";
import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { CheckIcon } from "@learning-tree/ui/icons/check";
import { CircleAlertIcon } from "@learning-tree/ui/icons/circle-alert";
import { FileTextIcon } from "@learning-tree/ui/icons/file-text";
import { LoaderCircleIcon } from "@learning-tree/ui/icons/loader-circle";
import { MicIcon } from "@learning-tree/ui/icons/mic";
import { SettingsPanel } from "./settings-panel";
import type { RecordingState } from "./use-voice-recording";
import { clockText, useVoiceRecording } from "./use-voice-recording";

// ファイルの欄で選べる形。中核が受ける拡張子にそろえる（設計書の「録音を確かめる」）
const acceptedFiles = ".wav,.mp3,.m4a,.aac,.ogg,.webm,.mp4,audio/*";
// 録音の時計に示す上限（秒）
const limitSeconds = 30;
const rejectedId = "voice-recording-rejected";
// 確かめている間に押せないボタンの見た目（queue-reorder と同じ）。フォーカスを残すため disabled にせず aria-disabled にする
const waitingClass = "aria-disabled:cursor-not-allowed aria-disabled:opacity-50";
// 押したボタンに出す回転の印（rules 10.7。web/ui の Button の pending と同じ）
const spinnerClass = "size-5 animate-spin";

type RecordingBodyProps = {
  state: RecordingState;
  onStart: () => void;
  onStop: () => void;
  onPickFile: () => void;
  onPlay: () => void;
  onReset: () => void;
  recordButtonRef: Ref<HTMLButtonElement>;
  stopButtonRef: Ref<HTMLButtonElement>;
  playButtonRef: Ref<HTMLButtonElement>;
  retryButtonRef: Ref<HTMLButtonElement>;
};

type IdleRowProps = Pick<RecordingBodyProps, "onStart" | "onPickFile" | "recordButtonRef"> & { checking: boolean };

// 録る前と、ファイルを確かめている間。確かめている間は押したボタンを残し、押せないことを aria-disabled で示し、
// 押した「ファイルを選ぶ」に回転の印を出す
function IdleRow({ onStart, onPickFile, recordButtonRef, checking }: IdleRowProps) {
  return (
    <>
      <div className="flex flex-wrap gap-2.5">
        <Button
          ref={recordButtonRef}
          variant="outline"
          className={waitingClass}
          aria-disabled={checking ? true : undefined}
          onClick={onStart}
        >
          <MicIcon />
          録音する
        </Button>
        <Button
          variant="outline"
          className={waitingClass}
          aria-disabled={checking ? true : undefined}
          aria-busy={checking ? true : undefined}
          onClick={onPickFile}
        >
          {checking ? <LoaderCircleIcon className={spinnerClass} /> : <FileTextIcon />}
          ファイルを選ぶ
        </Button>
      </div>
      {checking ? (
        <output className="text-caption text-muted-foreground">ファイルの長さを確かめています。</output>
      ) : (
        <span className="text-caption text-muted-foreground">
          初めて録音するときは、マイクを使う許可を求められます。ファイルは WAV・MP3・M4A などの音声を選べます。
        </span>
      )}
    </>
  );
}

type RecordingRowProps = Pick<RecordingBodyProps, "onStop" | "stopButtonRef"> & { elapsed: number; checking: boolean };

// 録っている間と、止めた録音を確かめている間。確かめている間は「止める」を残し、回転の印を出す
function RecordingRow({ onStop, stopButtonRef, elapsed, checking }: RecordingRowProps) {
  return (
    <div className="flex flex-wrap items-center gap-3.5 rounded-lg border border-border px-3.5 py-2.5">
      <span aria-hidden="true" className="size-2.5 rounded-full bg-destructive" />
      <output className="text-body font-bold">{checking ? "録音の長さを確かめています" : "録音中"}</output>
      <span className="text-body font-bold tabular-nums">
        {clockText(elapsed)} / {clockText(limitSeconds)}
      </span>
      <span className="flex-1 text-caption text-muted-foreground">30 秒で自動で止まります</span>
      <Button
        ref={stopButtonRef}
        variant="outline"
        className={waitingClass}
        aria-disabled={checking ? true : undefined}
        aria-busy={checking ? true : undefined}
        onClick={onStop}
      >
        {checking ? <LoaderCircleIcon className={spinnerClass} /> : null}
        止める
      </Button>
    </div>
  );
}

// 録音の今の状態に合わせた行
function RecordingBody(props: RecordingBodyProps) {
  const { state, onStop, onPlay, onReset, stopButtonRef, playButtonRef, retryButtonRef } = props;
  switch (state.kind) {
    case "idle": {
      return <IdleRow {...props} checking={false} />;
    }
    case "recording": {
      return <RecordingRow onStop={onStop} stopButtonRef={stopButtonRef} elapsed={state.elapsed} checking={false} />;
    }
    case "checking": {
      return state.source === "file" ? (
        <IdleRow {...props} checking />
      ) : (
        <RecordingRow onStop={onStop} stopButtonRef={stopButtonRef} elapsed={state.elapsed} checking />
      );
    }
    case "ready": {
      return (
        <div className="flex flex-wrap items-center gap-2.5">
          <Badge kind="success">
            <CheckIcon />
            録音 {clockText(state.seconds)}
          </Badge>
          <Button ref={playButtonRef} variant="outline" onClick={onPlay}>
            聞く
          </Button>
          <Button variant="outline" onClick={onReset}>
            録り直す
          </Button>
        </div>
      );
    }
    case "rejected": {
      return (
        <div className="flex flex-col items-start gap-2">
          <p id={rejectedId} className="flex items-start gap-1 text-label text-destructive">
            <CircleAlertIcon className="size-5 shrink-0" />
            {state.text.title}
            {state.text.description}
          </p>
          <Button ref={retryButtonRef} variant="outline" aria-describedby={rejectedId} onClick={onReset}>
            録り直す
          </Button>
        </div>
      );
    }
    default: {
      return null;
    }
  }
}

type FileInputProps = { inputRef: Ref<HTMLInputElement>; onChange: (event: ChangeEvent<HTMLInputElement>) => void };

// 「ファイルを選ぶ」が開く、隠したファイルの欄
function FileInput({ inputRef, onChange }: FileInputProps) {
  return <input ref={inputRef} type="file" accept={acceptedFiles} hidden tabIndex={-1} onChange={onChange} />;
}

// 録音から声を作る区画のうち、録音を受けて確かめるところ（デザインの Voice.dc.html の「録音」）。判断は use-voice-recording.ts にある。
// 読み上げる文の例・話した内容・声の名前・同意・「声を作る」は #46、声を作れない PC で区画を出さないのは性能を調べる #47 で足す
export function VoiceRecordingPanel() {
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
    stopButtonRef,
    playButtonRef,
    retryButtonRef,
    fileInputRef,
  } = useVoiceRecording();
  return (
    <SettingsPanel headingId="voice-recording-heading" title="録音から声を作る">
      <div ref={sectionRef} className="flex flex-col gap-4">
        <p className="text-label text-muted-foreground">
          自分の声か、本人の許可を得た声だけを登録できます。静かな場所で、ほかの人の声や音楽が入らないように 5〜30
          秒話してください。録音はこのPCの中だけで使います。
        </p>
        <div className="flex flex-col gap-2">
          <span className="text-caption font-bold">録音</span>
          <RecordingBody
            state={state}
            onStart={startRecording}
            onStop={stopRecording}
            onPickFile={pickFile}
            onPlay={play}
            onReset={reset}
            recordButtonRef={recordButtonRef}
            stopButtonRef={stopButtonRef}
            playButtonRef={playButtonRef}
            retryButtonRef={retryButtonRef}
          />
          <FileInput inputRef={fileInputRef} onChange={fileChosen} />
        </div>
      </div>
    </SettingsPanel>
  );
}
