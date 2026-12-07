import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { SettingsPanel } from "./settings-panel";
import { useVoiceCreate } from "./use-voice-create";
import { useVoiceRecording } from "./use-voice-recording";
import { SampleText, VoiceCreateForm, VoiceCreateResult } from "./voice-create-parts";
import { FileInput, RecordingBody } from "./voice-recording-rows";

// 録音から声を作る区画（デザインの Voice.dc.html の「録音から声を作る」）。録音の判断は use-voice-recording.ts、
// 話した内容・声の名前・同意と「声を作る」の判断は use-voice-create.ts にある。声を作れない PC では画面が区画ごと出さない
export function VoiceCreatePanel({ page }: { page: VoicePageResponse }) {
  const {
    state: recording,
    startRecording,
    stopRecording,
    pickFile,
    fileChosen,
    play,
    playSample,
    reset,
    sectionRef,
    recordButtonRef,
    stopButtonRef,
    playButtonRef,
    retryButtonRef,
    fileInputRef,
  } = useVoiceRecording();
  const { mountedRef, statusRef, sampleButtonRef, nameInputRef, createButtonRef, ...create } = useVoiceCreate({
    page,
    recording,
    playSample,
    resetRecording: reset,
  });
  return (
    <SettingsPanel headingId="voice-recording-heading" title="録音から声を作る">
      <div ref={sectionRef} className="flex flex-col gap-4">
        <p className="text-label text-muted-foreground">
          自分の声か、本人の許可を得た声だけを登録できます。静かな場所で、ほかの人の声や音楽が入らないように 5〜30
          秒話してください。録音はこのPCの中だけで使います。
        </p>
        <div ref={mountedRef} className="flex flex-col gap-4">
          {create.state.kind === "form" ? (
            <VoiceCreateForm
              create={create}
              nameInputRef={nameInputRef}
              createButtonRef={createButtonRef}
              sample={<SampleText onFill={create.fillSample} />}
            >
              <div className="flex flex-col gap-2">
                <span className="text-caption font-bold">録音</span>
                <RecordingBody
                  state={recording}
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
              </div>
            </VoiceCreateForm>
          ) : (
            <VoiceCreateResult create={create} statusRef={statusRef} sampleButtonRef={sampleButtonRef} />
          )}
          <FileInput inputRef={fileInputRef} onChange={fileChosen} />
        </div>
      </div>
    </SettingsPanel>
  );
}
