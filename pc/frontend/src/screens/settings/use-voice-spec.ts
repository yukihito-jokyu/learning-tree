import type { VoicePageResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { isCloneEngine } from "./use-voice-default";
import type { EngineOption } from "./use-voice-selection";

// 性能の知らせ。状態は色だけでなく、Banner の印と文でも示す（晴天の決まり）
export type SpecNotice = { kind: "success" | "warning"; title: string; description: string };

// 声の画面の、PC の性能と勧めるエンジンの判断（設計書の「PCの性能を調べてエンジンを勧める」と「設定 › 声」の表示状態）。
// 性能の知らせを決め、勧めるエンジンに「(おすすめ)」を付け、声を作れない PC では VoxCPM2 と OmniVoice を
// 「このPCでは使えません」として選べなくする。文はデザインの Voice.dc.html に合わせる
export function useVoiceSpec(page: VoicePageResponse, engineOptions: EngineOption[]) {
  const { clone, engine: recommended, reason } = page.recommended;

  const notice: SpecNotice = clone
    ? { kind: "success", title: "このPCは、録音から声を作れます", description: reason }
    : { kind: "warning", title: "このPCでは、録音から声を作れません", description: reason };

  return {
    // 録音から声を作れる PC か。false なら「録音から声を作る」の区画を出さず、録音から作った声を選べなくする
    canClone: clone,
    notice,
    engineOptions: engineOptions.map((option): EngineOption => {
      if (!clone && isCloneEngine(option.value)) {
        return {
          ...option,
          description: "このPCでは使えません。",
          status: { kind: "warning", text: "性能が足りません" },
          disabled: true,
        };
      }
      // 「(おすすめ)」は声を作れる PC で勧めたエンジンにだけ付ける。声を作れない PC は VOICEVOX しか選べないので付けない
      return clone && option.value === recommended ? { ...option, label: `${option.label}(おすすめ)` } : option;
    }),
  };
}
