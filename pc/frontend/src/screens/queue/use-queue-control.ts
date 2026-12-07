import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { useQuery } from "@tanstack/react-query";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import {
  queueControlQueryOptions,
  usePauseQueueControlMutation,
  useResumeQueueControlMutation,
} from "../../queries/queue-control";

// 作成キューを止める・再開するの判断（ui.md の「作成キュー」の「止める・再開するは「作成キューを止める・再開する」を呼ぶ」と、
// 設計書の「作成キューの運転の状態」）。部品はこの答えを見せるだけ

// 止めている間に見出しの下に出す知らせ（デザインの Queue.dc.html の注意の帯）。止める予約と止まった後で、次に起きることを分けて書く
const pausedBanners: Record<string, ErrorText> = {
  stopping: {
    title: "キューを止めています",
    description: "作成中の1本が終わったら止まります。再開すると、待っている依頼を順に作ります。",
  },
  stopped: {
    title: "キューを止めました",
    description: "待っている依頼は作りません。再開すると、待っている依頼を順に作ります。",
  },
};

// 止めた・再開した後の知らせ（デザインの Queue.dc.html の文）。止める予約のときだけ、作成中の1本の後に止まることを足す
const toggledToasts: Record<string, string> = {
  stopping: "キューを止めました。作成中の1本が終わったら止まります",
  stopped: "キューを止めました",
  active: "キューを再開しました",
};

// 運転の状態が止める予約か止まっているか
export function isPaused(runState: string | undefined): boolean {
  return runState === "stopping" || runState === "stopped";
}

// 見出しの右のボタンで、動いていれば止め、止めていれば再開する。答えの状態で知らせを出し、止めている間は注意の帯を出す。
// 止められなかった・再開できなかったときはその誤りを出し、次に押したときに消す。送っている間はボタンを押せなくし、答えが来るまで次を送らない。
// 送っている間はボタンが押せなくなってフォーカスが外れるので、答えが来たら（失敗でも）flushSync で押せるように描いてから、
// 今出ているボタン（止める⇔再開する）へフォーカスを戻す（rules 10.10）。誤りの帯は alert なので、移さなくても読み上げられる。
// 運転の状態をまだ読めていない（読み込み中・読めなかった）ときは、ボタンも帯も出さない
export function useQueueControl() {
  const { data } = useQuery(queueControlQueryOptions());
  const pause = usePauseQueueControlMutation();
  const resume = useResumeQueueControlMutation();
  // 送っている間。isPending ではなく useState で持ち、答えが来たら flushSync で押せるように描いてからフォーカスを戻すため
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ErrorText | null>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const runState = data?.runState;
  const paused = isPaused(runState);

  const toggle = async () => {
    if (runState === undefined || pending) {
      return;
    }
    setError(null);
    setPending(true);
    let failure: ErrorText | null = null;
    try {
      const res = paused ? await resume.mutateAsync() : await pause.mutateAsync();
      const message = toggledToasts[res?.runState ?? ""];
      if (message !== undefined) {
        showToast({ message });
      }
    } catch (error_) {
      failure = errorMessage(error_);
    }
    flushSync(() => {
      setPending(false);
      setError(failure);
    });
    buttonRef.current?.focus();
  };

  return {
    // ボタンを出すか（運転の状態を読めたか）
    ready: runState !== undefined,
    paused,
    banner: runState === undefined ? null : (pausedBanners[runState] ?? null),
    error,
    pending,
    // 見出しの右のボタン。答えが来たらここへフォーカスを戻す
    buttonRef,
    toggle: () => {
      void toggle();
    },
  };
}
