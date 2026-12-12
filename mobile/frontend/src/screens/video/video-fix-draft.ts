import { useSyncExternalStore } from "react";

// 手直しの画面の送りかけ。答え（成功か断り）が来るまで同じ client_request_id で送り直すので、画面を離れても消えないよう
// 画面の外に動画ごとに持つ（mobile-implement の rules 3。持つのはアプリを開いているあいだだけ）。場面の欄で直した文と直したいことも、
// 「設定を開く」や「動画に戻る」で画面を離れて戻っても残す（頼む画面と同じ）
export type VideoFixDraft = {
  // 保存（save_fix）の送りかけの client_request_id。答えが来たら null
  saving: string | null;
  // 指示での手直し（create_request）の送りかけの client_request_id と、その値で送った直したいこと。答えが来たら null。
  // 答えが来るまでは直したいことを変えても同じ値で送り（頼む画面と同じ）、PC が前の依頼を返したら、送った中身と今の中身を比べる
  requesting: PendingInstruct | null;
  // 書きかけの直したいこと
  instruction: string;
  // 場面の欄で直した文（欄の key ごと）。key は要素の ID（文のハッシュを含む）を持つので、読み直して中身が変わった欄の文は使われない
  edits: Record<string, string>;
};

export type PendingInstruct = { clientRequestId: string; instructions: string[] };

const emptyDraft: VideoFixDraft = { saving: null, requesting: null, instruction: "", edits: {} };

let drafts = new Map<string, VideoFixDraft>();
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function notify() {
  for (const listener of listeners) {
    listener();
  }
}

export function updateVideoFixDraft(videoId: string, change: (current: VideoFixDraft) => VideoFixDraft) {
  drafts = new Map(drafts).set(videoId, change(drafts.get(videoId) ?? emptyDraft));
  notify();
}

// このスマホを外したら、全ての動画の送りかけ（保存と指示での手直しの client_request_id）を消す。つなぎ直すと取り次ぎ役が新しい
// device_id を作るので、PC は前の依頼とまとめない。直した文と直したいことは残す（作業役の案（人の確認待ち、#261））
export function clearVideoFixPending() {
  drafts = new Map([...drafts].map(([videoId, draft]) => [videoId, { ...draft, saving: null, requesting: null }]));
  notify();
}

export function useVideoFixDraft(videoId: string): VideoFixDraft {
  return useSyncExternalStore(subscribe, () => drafts.get(videoId) ?? emptyDraft);
}

// テストの前に、送りかけを空に戻す
export function resetVideoFixDraft() {
  drafts = new Map();
}
