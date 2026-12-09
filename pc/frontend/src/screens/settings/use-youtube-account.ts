import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import {
  useConnectYouTubeAccountMutation,
  useDisconnectYouTubeAccountMutation,
  useSaveClientYouTubeAccountMutation,
} from "../../queries/youtube-account";
import { pickYouTubeClientFile } from "../../youtube-client-file";

export type YouTubeBanner = ErrorText & { kind: "destructive" | "warning" };

// Google に取り消しを送れなかったときの文（設計書の「YouTubeのアカウントをつなぐ」の切断後の扱い）
export const revokeFailedBanner: YouTubeBanner = {
  kind: "warning",
  title: "外しました。Google には取り消しを送れませんでした。",
  description: "Google のアカウントの「サードパーティのアクセス」からも外してください。",
};

// 別のチャンネルにつなぎ直したが、前のチャンネルの許可を Google に取り消せなかったときの文
export const previousRevokeFailedBanner: YouTubeBanner = {
  kind: "warning",
  title: "つなぎ直しました。前のアカウントの許可を Google から取り消せませんでした。",
  description: "前の Google のアカウントの「サードパーティのアクセス」から外してください。",
};

// 設定の YouTube の区画の判断。OAuth クライアントの JSON を選んで保存する、ブラウザーで許可を待つ（やめるで取り消す）、
// 確かめてから外す。誤りは区画の Banner に1つだけ出し、成功は Toast で知らせる。
// 外した後は「外す」が無くなるので、フォーカスを「つなぐ」へ移す
export function useYouTubeAccount() {
  const [banner, setBanner] = useState<YouTubeBanner | null>(null);
  const [waiting, setWaiting] = useState(false);
  const [confirmingDisconnect, setConfirmingDisconnect] = useState(false);
  const saveClient = useSaveClientYouTubeAccountMutation();
  const connectMutation = useConnectYouTubeAccountMutation();
  const disconnectMutation = useDisconnectYouTubeAccountMutation();
  const abort = useRef<AbortController | null>(null);
  const connectButtonRef = useRef<HTMLButtonElement>(null);

  const showError = (error: unknown) => {
    setBanner({ kind: "destructive", ...errorMessage(error) });
  };

  const pickClient = async () => {
    setBanner(null);
    let picked: string | null;
    try {
      picked = await pickYouTubeClientFile();
    } catch (error) {
      showError(error);
      return;
    }
    // 窓を閉じたときは何もしない
    if (picked === null) {
      return;
    }
    try {
      await saveClient.mutateAsync({ path: picked });
      showToast({ message: "OAuth クライアントを保存しました" });
    } catch (error) {
      showError(error);
    }
  };

  const connect = async () => {
    setBanner(null);
    const controller = new AbortController();
    abort.current = controller;
    setWaiting(true);
    try {
      const account = await connectMutation.mutateAsync(controller.signal);
      showToast({ message: `「${account.channelTitle}」につなぎました` });
      if (account.previousRevokeFailed) {
        setBanner(previousRevokeFailedBanner);
      }
    } catch (error) {
      // 学習者が「やめる」で取り消したときは、自分の操作なので誤りを出さない
      if (!controller.signal.aborted) {
        showError(error);
      }
    }
    setWaiting(false);
  };

  const cancelConnect = () => {
    abort.current?.abort();
    setWaiting(false);
  };

  const disconnect = async () => {
    setBanner(null);
    try {
      const result = await disconnectMutation.mutateAsync();
      if (result.revoked) {
        showToast({ message: "YouTube のアカウントを外しました" });
      } else {
        setBanner(revokeFailedBanner);
      }
    } catch (error) {
      showError(error);
    }
    flushSync(() => {
      setConfirmingDisconnect(false);
    });
    connectButtonRef.current?.focus();
  };

  return {
    banner,
    pickClient,
    savingClient: saveClient.isPending,
    connect,
    waiting,
    cancelConnect,
    connectButtonRef,
    confirmingDisconnect,
    openDisconnect: () => {
      setBanner(null);
      setConfirmingDisconnect(true);
    },
    closeDisconnect: () => {
      setConfirmingDisconnect(false);
    },
    disconnect,
    disconnecting: disconnectMutation.isPending,
  };
}
