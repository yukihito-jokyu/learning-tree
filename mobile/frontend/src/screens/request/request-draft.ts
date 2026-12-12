import { useSyncExternalStore } from "react";
import { emptyValues } from "./request-check";
import type { AgentChoice, RequestValues } from "./request-check";

// 送りかけている依頼。答え（成功か断り）が来るまで、中身を変えても同じ client_request_id で送り直す（features.md の「作成キューに
// 入れる依頼を作る」の再送。PC が同じ組の前の依頼を返し、2つ入らない）。bodies は、この値で送った中身（JSON）の全て
// （人が決めた（2026-12-10、PR #270 の質問で答えた））
export type PendingRequest = { clientRequestId: string; bodies: string[] };

// 送った後に示す依頼の題（元の動画は題、派生は用語。PC が仮の題にするのと同じ）と、前に送った依頼が入っていて、今の中身とは
// 違ったか。違ったときは、直した中身はまだ送っていないと示し、前の依頼の題はこの画面では分からないので示さない
// （人が決めた（2026-12-10、PR #270 の質問で答えた））。requestId は PC が返した依頼の ID で、作成キューの何番目に入ったかを
// 探すのに使う（人が決めた（2026-12-10、PR #276 の質問で答えた））
export type SentRequest = { title: string; duplicate: boolean; requestId: string };

// 頼む画面の書きかけ。住所を移ると画面が外れるので画面の外に持ち、タブを移ったり動画を選び直したりして戻っても、入れた値・
// 送りかけ・送った後の表示を残す。送った後の表示も残すのは、残さないと送った値のまま送り直せてしまうため。持つのはアプリを
// 開いているあいだだけで、閉じると消える（どれも人が決めた（2026-12-10、PR #270 の質問で答えた））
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

// 送った後の表示を閉じる。動画の画面の「派生を頼む」から来たときに、前に送った後の表示ではなく入力を示す。表示が無ければ
// 何もしない（書きかけを消さない）（人が決めた（2026-12-10、PR #270 の質問で答えた））
export function closeRequestSent() {
  updateRequestDraft((current) => {
    if (current.sent === undefined) {
      return current;
    }
    return { ...current, sent: undefined, values: current.sent.duplicate ? current.values : emptyValues };
  });
}

// このスマホを外したら、送りかけと送った後の表示を消す。どちらも前のつなぎの依頼（client_request_id と PC が返した依頼の ID）を
// 指していて、つなぎ直すと取り次ぎ役が新しい device_id を作るので、PC は前の依頼とまとめない。送った後の表示は closeRequestSent と
// 同じに閉じ、入れた値は残す（作業役の案（人の確認待ち、#261））
export function clearRequestPending() {
  closeRequestSent();
  updateRequestDraft((current) => (current.pending === null ? current : { ...current, pending: null }));
}

// テストの前に、書きかけを空に戻す
export function resetRequestDraft() {
  draft = initialDraft;
}
