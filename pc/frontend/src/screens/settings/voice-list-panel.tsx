import type * as React from "react";
import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { SettingsPanel } from "./settings-panel";
import type { VoiceRow } from "./use-voice-selection";
import { TryIcon } from "./try-icon";
import { tryLockedClass, tryingText } from "./use-voice-try";

type VoiceListPanelProps = {
  // local-tts を使えなければ null
  voices: VoiceRow[] | null;
  onMakeDefault: (name: string) => void;
  // 「既定にする」を送っている声の名前。送っている間は押したボタンを残し、押せないことを aria-disabled で示す
  sending: string | null;
  // 既定にした後にフォーカスを移す一覧（押した「既定にする」が消えるため）
  listRef: React.Ref<HTMLUListElement>;
  // 「聞く」。trying は読ませている声の名前、tryLocked はどれかの声（VOICEVOX を含む）を読ませている間
  onTry: (name: string) => void;
  trying: string | null;
  tryLocked: boolean;
  // 録音から声を作れる PC か。作れない PC では録音から作った声で読み上げられないので、「聞く」と「既定にする」を押せなくする
  canClone: boolean;
};

// 一覧の中身。local-tts を使えないときと、声がまだ無いときは文だけを出す
function VoiceList({
  voices,
  onMakeDefault,
  sending,
  listRef,
  onTry,
  trying,
  tryLocked,
  canClone,
}: VoiceListPanelProps) {
  if (voices === null) {
    return <p className="text-label text-muted-foreground">local-tts を使えないため、声の一覧を読めません。</p>;
  }
  if (voices.length === 0) {
    return <p className="text-label text-muted-foreground">録音から作った声はまだありません。</p>;
  }
  return (
    <ul ref={listRef} tabIndex={-1} aria-label="録音から作った声の一覧" className="flex flex-col outline-none">
      {voices.map((voice) => (
        <li key={voice.name} className="flex items-center gap-3.5 border-t border-border px-1 py-2 first:border-t-0">
          <div className="flex min-w-0 flex-1 flex-col gap-0.5">
            <div className="flex items-center gap-2">
              <span className="text-body font-bold">{voice.name}</span>
              {voice.isDefault ? <Badge>既定</Badge> : null}
            </div>
            <span className="text-caption text-muted-foreground">{voice.meta}</span>
            <span className="truncate text-caption text-muted-foreground">{voice.transcript}</span>
          </div>
          {/* 読ませている間は押したボタンを残し、押せないことを aria-disabled と Button の disabled と同じ見た目で示す
              （フォーカスを落とさない）。読ませている声には Button の pending と同じ回転の印を出す */}
          <Button
            variant="outline"
            className={tryLockedClass}
            aria-label={`${voice.name}を聞く`}
            disabled={!canClone}
            aria-disabled={tryLocked ? true : undefined}
            aria-busy={trying === voice.name ? true : undefined}
            onClick={() => {
              onTry(voice.name);
            }}
          >
            <TryIcon trying={trying === voice.name} play={false} />
            聞く
          </Button>
          {voice.isDefault ? null : (
            <Button
              variant="outline"
              aria-label={`${voice.name}を既定にする`}
              data-voice={voice.name}
              disabled={!canClone}
              aria-disabled={sending === null ? undefined : true}
              aria-busy={sending === voice.name ? true : undefined}
              onClick={() => {
                onMakeDefault(voice.name);
              }}
            >
              既定にする
            </Button>
          )}
        </li>
      ))}
    </ul>
  );
}

// 録音から作った声の区画。名前・既定・長さと登録の日・文字起こしの先頭と「聞く」「既定にする」を並べる（デザインの Voice.dc.html）
export function VoiceListPanel(props: VoiceListPanelProps) {
  return (
    <SettingsPanel headingId="voice-list-heading" title="録音から作った声">
      {props.canClone ? null : (
        <p className="text-label text-muted-foreground">このPCでは、録音から作った声で読み上げられません。</p>
      )}
      <VoiceList {...props} />
      {props.trying === null ? null : <output className="text-caption text-muted-foreground">{tryingText}</output>}
    </SettingsPanel>
  );
}
