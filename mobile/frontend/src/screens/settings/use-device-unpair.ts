import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { showToast } from "@learning-tree/ui/components/toast";
import { errorMessage } from "../../error-messages";
import { useUnpairDeviceMutation } from "../../queries/device";
import { clearDeviceRejected } from "../../device-rejected";
import { clearRequestPending } from "../request/request-draft";
import { clearVideoFixPending } from "../video/video-fix-draft";

export type UnpairBanner = { kind: "warning" | "destructive"; title: string; description: string };

// PC で外せなかったときの帯（設計書「スマホとPCをつなぐ・外す」の4の「PCの一覧からも外してください」。説明の文は
// 作業役の案（人の確認待ち、#261））
const pcNotUnpaired: UnpairBanner = {
  kind: "warning",
  title: "PCの一覧からも外してください。",
  description: "PCに外したことを伝えられませんでした。PCの設定の「つないでいる端末」から、このスマホを外してください。",
};

// 設定の「PC」の区画の「このスマホを外す」の判断（ui.md の「スマホアプリ キューと設定」）。確かめの窓の後に外し、
// 外せたら Toast（デザインの「このスマホを外しました」）を出す。PC で外せなかったときと、外せなかったときは区画の帯で示す。
// 外せたら、頼む画面と手直しの画面の送りかけも消す。外すと「外す」のボタンは無くなるので、窓を閉じたら区画の題へフォーカスを移す（作業役の案（人の確認待ち、#261））
// paired は、このスマホが今つないであるか。「PCの一覧からも外してください」の帯は、つなぎ直したら返さない
export function useDeviceUnpair(paired: boolean) {
  const [confirming, setConfirming] = useState(false);
  const [banner, setBanner] = useState<UnpairBanner>();
  const mutation = useUnpairDeviceMutation();
  const heading = useRef<HTMLHeadingElement | null>(null);

  const unpair = async () => {
    let next: UnpairBanner | undefined;
    try {
      const result = await mutation.mutateAsync();
      // 自分で外したので、断られた理由の帯は出さない（外している間に読み直して印が付いても消す。#318）
      clearDeviceRejected();
      clearRequestPending();
      clearVideoFixPending();
      showToast({ message: "このスマホを外しました" });
      next = result?.pcUnpaired === true ? undefined : pcNotUnpaired;
    } catch (error) {
      next = { kind: "destructive", ...errorMessage(error) };
    }
    flushSync(() => {
      setBanner(next);
      setConfirming(false);
    });
    heading.current?.focus();
  };

  return {
    confirming,
    openConfirm: () => {
      setBanner(undefined);
      setConfirming(true);
    },
    cancel: () => {
      setConfirming(false);
    },
    unpair,
    pending: mutation.isPending,
    banner: banner?.kind === "warning" && paired ? undefined : banner,
    headingRef: (element: HTMLHeadingElement | null) => {
      heading.current = element;
    },
  };
}
