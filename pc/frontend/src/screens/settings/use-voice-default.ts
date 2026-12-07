import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import type {
  VoicePageResponse,
  VoiceSelection,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { showToast } from "@learning-tree/ui/components/toast";
import type { useSaveVoiceMutation } from "../../queries/voice";

// 録音から声を作れるエンジン。この2つの間では声の名前を保つ（設計書の「声の画面で、使うエンジンと声を選び、試しに聞く」の2）
const cloneEngines = ["voxcpm2", "omnivoice"] as const;
// local-tts の既定のエンジン。VOICEVOX を選んでいるときに録音から作った声を既定にしたら、このエンジンで読む
export const defaultCloneEngine = "voxcpm2";

export function isCloneEngine(engine: string): boolean {
  return cloneEngines.some((e) => e === engine);
}

export type VoiceDefaultOptions = {
  page: VoicePageResponse;
  // 今の選び方（保存の間は送った値）
  selection: VoiceSelection;
  // 声の画面で共通の保存。誤りは呼ぶ側が Banner に出す
  mutation: ReturnType<typeof useSaveVoiceMutation>;
};

// 録音から作った声の「既定にする」の判断。送っている間は押したボタンを残し（押しても何もしない）、フォーカスを body に落とさない。
// 答えが来たら描き終えてからフォーカスを移す。成功なら押したボタンが消えるので一覧へ、失敗なら残った押したボタンへ戻す
export function useVoiceDefault({ page, selection, mutation }: VoiceDefaultOptions) {
  const list = useRef<HTMLUListElement>(null);
  // 「既定にする」を送っている声の名前
  const [sendingDefault, setSendingDefault] = useState<string | null>(null);

  const send = async (name: string) => {
    if (sendingDefault !== null) {
      return;
    }
    const engine = isCloneEngine(selection.engine) ? selection.engine : defaultCloneEngine;
    mutation.reset();
    setSendingDefault(name);
    try {
      await mutation.mutateAsync({ selection: { ...selection, engine, voice: name } });
      flushSync(() => {
        setSendingDefault(null);
      });
      showToast({ message: `既定の声を ${name} にしました` });
      list.current?.focus();
    } catch {
      // 誤りは mutation.error から Banner に出す
      flushSync(() => {
        setSendingDefault(null);
      });
      list.current?.querySelector<HTMLButtonElement>(`button[data-voice="${name}"]`)?.focus();
    }
  };

  return {
    makeDefault: (name: string) => {
      void send(name);
    },
    sendingDefault,
    listRef: list,
    // 一覧の既定の印を決める選び方。送っている間は記録の値にし、押したボタンを消さない
    shownDefault: sendingDefault === null ? selection : page.selection,
  };
}
