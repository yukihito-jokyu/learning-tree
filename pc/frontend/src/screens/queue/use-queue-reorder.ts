import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import type { RequestResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorMessage } from "../../error-messages";
import { useReorderRequestMutation } from "../../queries/request";

// 待ちの依頼の順番を変える判断（ui.md の「作成キュー」の「順番を変える」）。部品はこの答えを見せるだけ

export type ReorderDirection = "up" | "down";

export type QueueReorderOptions = {
  // 作成キューのすべての依頼。待ちのいちばん上か下かを数えるのに使う
  requests: readonly RequestResponse[];
  // 選んでいる依頼。待ちでなくなったら、ボタンを消して誤りだけを残す
  request: RequestResponse;
};

type ErrorText = ReturnType<typeof errorMessage>;

// 中核は、待ちの依頼だけを数えて隣と入れ替える（作成中・失敗は飛ばし、越えられない）。
// 画面も同じ数え方で、選んだ依頼が待ちのいちばん上か下かを決める。絞り込みにかかわらず、すべての依頼で数える
export function reorderEdges(
  requests: readonly RequestResponse[],
  requestId: string,
): { canMoveUp: boolean; canMoveDown: boolean } {
  const waiting = requests
    .filter((request) => request.state === "waiting")
    .toSorted((a, b) => a.queuePosition - b.queuePosition);
  const index = waiting.findIndex((request) => request.id === requestId);
  return { canMoveUp: index > 0, canMoveDown: index !== -1 && index < waiting.length - 1 };
}

// STATE_CONFLICT は、作成キューでは「状態が変わりました」と示して読み直す（ui.md の「作成キュー」の保存結果）。
// 処理役が先に取り出したときなどに起きる。ほかのコードは共通の文にする
export function reorderErrorText(error: unknown): ErrorText {
  if (
    error instanceof Error &&
    typeof error.cause === "object" &&
    error.cause !== null &&
    "code" in error.cause &&
    error.cause.code === "STATE_CONFLICT"
  ) {
    return { title: "状態が変わりました。", description: "作成キューを読み直しました。順番を確かめてください。" };
  }
  return errorMessage(error);
}

// 端の向きと、送っている間は押しても何もしない。ボタンを disabled にするとフォーカスが外れて、
// キーボードで続けて動かせなくなるので、部品は aria-disabled で示し、押されたらここで止める。
// 誤りは選んでいる依頼が待ちでなくなっても残す（処理役が先に取り出すと、読み直しでボタンが消えるため）。
// そのときは押したボタンが消えてフォーカスが body に落ちるので、誤りを描いてから誤りの文へ移す
export function useQueueReorder({ requests, request }: QueueReorderOptions) {
  const mutation = useReorderRequestMutation();
  const [error, setError] = useState<unknown>(null);
  const banner = useRef<HTMLDivElement | null>(null);
  const waiting = request.state === "waiting";
  const { canMoveUp, canMoveDown } = reorderEdges(requests, request.id);

  const move = async (direction: ReorderDirection) => {
    const allowed = direction === "up" ? canMoveUp : canMoveDown;
    if (!allowed || mutation.isPending) {
      return;
    }
    setError(null);
    try {
      await mutation.mutateAsync({ requestId: request.id, expectedRevision: request.revision, direction });
      showToast({ message: "並べ替えました" });
    } catch (error_) {
      flushSync(() => {
        setError(error_);
      });
      // 押したボタンが残る失敗（版の違い・端になった・通信）ではフォーカスを動かさず、続けて押し直せるようにする。
      // 誤りの文は Banner の alert で読まれる。ボタンが先に消えて body に落ちていたときだけ、誤りの文へ移す。
      // 読み直しの後の状態は引数からは古いので、DOM で決める。誤りより後にボタンが消えるときは controlsRef が移す
      const focused = document.activeElement;
      if (focused === null || focused === document.body) {
        banner.current?.focus();
      }
    }
  };

  // ボタンの行。読み直しで選んだ依頼が待ちでなくなって行が消えるとき、フォーカスがその中にあり、誤りを出していれば、
  // body に落ちる代わりに誤りの文へ移す（外れたかは描き終えた後でないと分からないので、次のマイクロタスクで見る）
  const controlsRef = (element: HTMLDivElement | null) => () => {
    if (element?.contains(document.activeElement) !== true) {
      return;
    }
    queueMicrotask(() => {
      // 描き直すたびに古い ref の後始末も呼ばれるので、行が本当に外れたときだけ移す
      if (!element.isConnected) {
        banner.current?.focus();
      }
    });
  };

  return {
    waiting,
    controlsRef,
    canMoveUp,
    canMoveDown,
    pending: mutation.isPending,
    error: error === null ? null : reorderErrorText(error),
    bannerRef: banner,
    moveUp: () => {
      void move("up");
    },
    moveDown: () => {
      void move("down");
    },
  };
}
