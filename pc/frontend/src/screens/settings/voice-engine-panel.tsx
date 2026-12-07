import { Badge } from "@learning-tree/ui/components/badge";
import { Button } from "@learning-tree/ui/components/button";
import { Radio } from "@learning-tree/ui/components/radio";
import { Select } from "@learning-tree/ui/components/select";
import { CheckIcon } from "@learning-tree/ui/icons/check";
import { TriangleAlertIcon } from "@learning-tree/ui/icons/triangle-alert";
import { SettingsPanel } from "./settings-panel";
import { TryIcon } from "./try-icon";
import type { EngineOption, EngineStatus, SpeakerOption } from "./use-voice-selection";
import { tryLockedClass, tryingText } from "./use-voice-try";

type VoiceEnginePanelProps = {
  engine: string;
  engineOptions: EngineOption[];
  onPickEngine: (engine: string) => void;
  speaker: number;
  // VOICEVOX ENGINE が答えなければ null
  speakerOptions: SpeakerOption[] | null;
  onPickSpeaker: (id: number) => void;
  credit: string | null;
  nonCommercial: boolean;
  onRecheck: () => void;
  // 「試しに聞く」。trying は VOICEVOX の話者を読ませている間、tryLocked はどれかの声を読ませている間
  onTry: () => void;
  trying: boolean;
  tryLocked: boolean;
};

// 状態は色だけでなく印と文でも示す（晴天の決まり）
function StatusBadge({ status }: { status: EngineStatus }) {
  return status.kind === "success" ? (
    <Badge kind="success">
      <CheckIcon />
      {status.text}
    </Badge>
  ) : (
    <Badge kind="warning">
      <TriangleAlertIcon />
      {status.text}
    </Badge>
  );
}

// 使うエンジンの区画。3つのエンジンを準備の状態と並べ、VOICEVOX を選んでいるときは話者と表記、
// 「試しに聞く」、または「VOICEVOX が起動していません」と「確かめ直す」を出す（デザインの Voice.dc.html）
export function VoiceEnginePanel({
  engine,
  engineOptions,
  onPickEngine,
  speaker,
  speakerOptions,
  onPickSpeaker,
  credit,
  nonCommercial,
  onRecheck,
  onTry,
  trying,
  tryLocked,
}: VoiceEnginePanelProps) {
  return (
    <SettingsPanel headingId="voice-engine-heading" title="使うエンジン">
      <p className="text-label text-muted-foreground">
        動画のナレーションを作るエンジンです。PCの性能を調べて、おすすめを選んであります。
      </p>
      <Radio
        legend="エンジン"
        legendClassName="sr-only"
        name="voice-engine"
        options={engineOptions.map((option) => ({ ...option, aside: <StatusBadge status={option.status} /> }))}
        value={engine}
        onValueChange={onPickEngine}
      />
      {engine === "voicevox" ? (
        <div className="flex flex-col gap-3 rounded-lg bg-background px-4 py-3.5">
          {speakerOptions === null ? (
            <div className="flex flex-wrap items-center gap-3">
              <span className="flex-1 text-body">
                VOICEVOX が起動していません。このPCで VOICEVOX を起動してから、確かめ直してください。
              </span>
              <Button variant="outline" onClick={onRecheck}>
                確かめ直す
              </Button>
            </div>
          ) : (
            <>
              <div className="grid grid-cols-2 items-end gap-3">
                <Select
                  label="話者"
                  value={speaker}
                  onChange={(event) => {
                    onPickSpeaker(Number(event.target.value));
                  }}
                >
                  {speakerOptions.map((option) => (
                    <option key={option.id} value={option.id}>
                      {option.label}
                    </option>
                  ))}
                </Select>
                {/* 読ませている間は押したボタンを残し、押せないことを aria-disabled と Button の disabled と同じ見た目で示す
                    （フォーカスを落とさない）。読ませている間は Button の pending と同じ回転の印にする */}
                <Button
                  variant="outline"
                  className={`justify-self-start ${tryLockedClass}`}
                  aria-disabled={tryLocked ? true : undefined}
                  aria-busy={trying ? true : undefined}
                  onClick={onTry}
                >
                  <TryIcon trying={trying} play />
                  試しに聞く
                </Button>
              </div>
              {trying ? <output className="text-caption text-muted-foreground">{tryingText}</output> : null}
              {nonCommercial ? (
                <Badge kind="warning" className="self-start">
                  <TriangleAlertIcon />
                  この話者は、営利の目的では使えません
                </Badge>
              ) : null}
              {credit === null ? null : (
                <p className="text-caption text-muted-foreground">
                  この話者で作った動画には、YouTube の説明の最後に「{credit}
                  」を自動で入れます。キャラクターごとの利用規約に従ってください。
                </p>
              )}
            </>
          )}
        </div>
      ) : null}
    </SettingsPanel>
  );
}
