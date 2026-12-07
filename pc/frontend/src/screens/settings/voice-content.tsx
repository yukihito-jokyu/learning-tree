import { Banner } from "@learning-tree/ui/components/banner";
import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { useVoiceSelection } from "./use-voice-selection";
import { useVoiceSpec } from "./use-voice-spec";
import { VoiceEnginePanel } from "./voice-engine-panel";
import { VoiceListPanel } from "./voice-list-panel";

type VoiceContentProps = {
  page: VoicePageResponse;
  onRecheck: () => void;
};

// 声の画面の中身。判断は use-voice-selection.ts にあり、ここは区画へ渡すだけ
export function VoiceContent({ page, onRecheck }: VoiceContentProps) {
  const {
    selection,
    engineOptions,
    pickEngine,
    speakerOptions,
    pickSpeaker,
    credit,
    nonCommercial,
    voices,
    makeDefault,
    sendingDefault,
    listRef,
    bannerText,
  } = useVoiceSelection(page);
  const spec = useVoiceSpec(page, engineOptions);

  return (
    <>
      <Banner kind={spec.notice.kind} title={spec.notice.title} description={spec.notice.description} />
      {page.error === "" ? null : (
        <Banner
          kind="warning"
          title="local-tts を使えません"
          description={`VoxCPM2 と OmniVoice の準備の状態と、録音から作った声を読めませんでした。理由：${page.error}`}
        />
      )}
      {bannerText === null ? null : (
        <Banner kind="destructive" title={bannerText.title} description={bannerText.description} />
      )}
      <VoiceEnginePanel
        engine={selection.engine}
        engineOptions={spec.engineOptions}
        onPickEngine={pickEngine}
        speaker={selection.speaker}
        speakerOptions={speakerOptions}
        onPickSpeaker={pickSpeaker}
        credit={credit}
        nonCommercial={nonCommercial}
        onRecheck={onRecheck}
      />
      <VoiceListPanel
        voices={voices}
        onMakeDefault={makeDefault}
        sending={sendingDefault}
        listRef={listRef}
        canClone={spec.canClone}
      />
    </>
  );
}
