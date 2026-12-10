import { useSyncExternalStore } from "react";

// 手直しの画面の送りかけ。答え（成功か断り）が来るまで同じ client_request_id で送り直すので、画面を離れても消えないよう
// 画面の外に動画ごとに持つ（mobile-implement の rules 3。持つのはアプリを開いているあいだだけ）。直したいことも、頼む前に
// 画面を離れて戻っても残す。場面の欄の直した文は、内容の版と一緒でないと保存できないので画面の中に持つ
export type VideoFixDraft = {
  // 保存（save_fix）の送りかけの client_request_id。答えが来たら null
  saving: string | null;
  // 指示での手直し（create_request）の送りかけの client_request_id。答えが来たら null
  requesting: string | null;
  // 書きかけの直したいこと
  instruction: string;
};

const emptyDraft: VideoFixDraft = { saving: null, requesting: null, instruction: "" };

let drafts = new Map<string, VideoFixDraft>();
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function updateVideoFixDraft(videoId: string, change: (current: VideoFixDraft) => VideoFixDraft) {
  drafts = new Map(drafts).set(videoId, change(drafts.get(videoId) ?? emptyDraft));
  for (const listener of listeners) {
    listener();
  }
}

export function useVideoFixDraft(videoId: string): VideoFixDraft {
  return useSyncExternalStore(subscribe, () => drafts.get(videoId) ?? emptyDraft);
}

// テストの前に、送りかけを空に戻す
export function resetVideoFixDraft() {
  drafts = new Map();
}
