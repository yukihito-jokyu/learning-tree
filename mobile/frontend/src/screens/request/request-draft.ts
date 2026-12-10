import { useSyncExternalStore } from "react";
import { emptyValues } from "./request-check";
import type { AgentChoice, RequestValues } from "./request-check";

// 送りかけている依頼。答え（成功か断り）が来るまで、中身を変えても同じ client_request_id で送り直す（features.md の「作成キューに
// 入れる依頼を作る」の再送。PC が同じ組の前の依頼を返し、2つ入らない。人が決めた（2026-12-10、PR #270 の質問で答えた））
export type PendingRequest = { clientRequestId: string };

// 送った後に示す依頼の題（元の動画は題、派生は用語。PC が仮の題にするのと同じ）と、前に送った依頼が入っていたか。
// 入っていたときは、前の依頼の題がこの画面では分からないので、題を示さない
export type SentRequest = { title: string; duplicate: boolean };

// 頼む画面の書きかけ。住所を移ると画面が外れるので、アプリを開いているあいだは画面の外に持ち、タブを移ったり
// 動画を選び直したりして戻っても、入れた値・送りかけ・送った後の表示を残す（入れた値と送りかけは人が決めた（2026-12-10、PR #270 の質問で答えた）。
// 送った後の表示も残すのは、残さないと送った値のまま送り直せてしまうため。作業役の案（人の確認待ち、#77））
export type RequestDraft = {
  values: RequestValues;
  // 選び直したテンプレート。選んでいなければ null
  pickedTemplateId: string | null;
  agent: AgentChoice;
  pending: PendingRequest | null;
  sent: SentRequest | undefined;
};

const initialDraft: RequestDraft = {
  values: emptyValues,
  pickedTemplateId: null,
  agent: "",
  pending: null,
  sent: undefined,
};

let draft = initialDraft;
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function snapshot() {
  return draft;
}

export function updateRequestDraft(change: (current: RequestDraft) => RequestDraft) {
  draft = change(draft);
  for (const listener of listeners) {
    listener();
  }
}

export function useRequestDraft(): RequestDraft {
  return useSyncExternalStore(subscribe, snapshot);
}

// 送った後の表示を閉じる。動画の画面の「派生を頼む」から来たときに、前に送った後の表示ではなく入力を示す（作業役の案（人の確認待ち、#77））
export function closeRequestSent() {
  updateRequestDraft((current) => ({
    ...current,
    sent: undefined,
    values: current.sent?.duplicate === true ? current.values : emptyValues,
  }));
}

// テストの前に、書きかけを空に戻す
export function resetRequestDraft() {
  draft = initialDraft;
}
