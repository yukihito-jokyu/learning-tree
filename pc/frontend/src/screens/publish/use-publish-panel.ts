import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { showToast } from "@learning-tree/ui/components/toast";
import type { PublicationResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { usePublishPublicationMutation } from "../../queries/publication";
import { videoListQueryOptions } from "../../queries/video";

// 送る前の検査（ui.md の「範囲が選んだ元の動画なら1つ以上選ぶ」）に落ちたときに、元の動画の一覧の下に出す文
export const rootsRuleText = "載せる元の動画を1つ以上選んでください。";

// 写す。写せなければ（ブラウザーが許さないなど）知らせで伝え、文は画面に残っているので手で写せる
async function copy(text: string, done: string) {
  try {
    await navigator.clipboard.writeText(text);
    showToast({ message: done });
  } catch {
    showToast({ message: "コピーできませんでした。表示を選んで写してください" });
  }
}

// 公開の確かめに出す載せる範囲の文
function scopeTextOf(scope: string, pickedTitles: string[]): string {
  return scope === "all" ? "すべての動画" : `${pickedTitles.join("、")} とその派生`;
}

// 断られた理由の Banner の文。YOUTUBE_NOT_CONNECTED なら設定の YouTube への移り方も示す
function bannerOf(error: unknown): (ErrorText & { toSettings: boolean }) | null {
  if (error === null) {
    return null;
  }
  return { ...errorMessage(error), toSettings: errorCode(error) === "YOUTUBE_NOT_CONNECTED" };
}

export type PublishPanelOptions = {
  // 選んだプロジェクトの公開。知らせで読み直したら新しい値で渡し直す
  publication: PublicationResponse;
};

// まだ公開ページが無い状態（公開していない・公開の準備中）では「公開する」、ある状態では「反映する」にする
function isFirstPublish(state: string): boolean {
  return state === "unpublished" || state === "preparing";
}

// Web公開の管理の、選んだプロジェクトの欄の判断（publish/ui.md の「Web公開の管理」）。載せる範囲・見られる人の値、送る前の
// 検査、公開の確かめのモーダル、作った合言葉を1度だけ示すこと、誤りの Banner を持つ。
// 「公開する」は確かめのモーダル（やめるに先に移る）の後に、「反映する」と合言葉の「作り直す」はすぐに送る（作業役の案（人の確認待ち、#86））
export function usePublishPanel({ publication }: PublishPanelOptions) {
  const mutation = usePublishPublicationMutation();
  const videos = useQuery(videoListQueryOptions(publication.projectId));
  const [scope, setScope] = useState(publication.scope);
  const [roots, setRoots] = useState<string[]>(publication.rootVideoIDs ?? []);
  const [viewer, setViewer] = useState(publication.viewer);
  const [checked, setChecked] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const [passphrase, setPassphrase] = useState<string | null>(null);

  const first = isFirstPublish(publication.state);
  const rootVideos = (videos.data ?? []).filter((video) => video.parentVideoId === null);
  const pickedTitles = rootVideos.filter((video) => roots.includes(video.id)).map((video) => video.title);
  const rootsMissing = scope === "selected" && roots.length === 0;

  const toggleRoot = (videoId: string) => {
    setRoots((current) => (current.includes(videoId) ? current.filter((id) => id !== videoId) : [...current, videoId]));
  };

  const send = async (renewPassphrase: boolean) => {
    setError(null);
    try {
      const res = await mutation.mutateAsync({
        projectId: publication.projectId,
        scope,
        rootVideoIDs: scope === "selected" ? roots : [],
        viewer,
        renewPassphrase,
      });
      setConfirming(false);
      setPassphrase(res.passphrase);
      showToast({
        message: first
          ? `「${publication.projectName}」の公開を始めました`
          : `「${publication.projectName}」の反映を始めました`,
      });
    } catch (error_) {
      setConfirming(false);
      setError(error_);
    }
  };

  // 主ボタン。範囲の検査に落ちたら送らず、一覧の下に文を出す。「公開する」は確かめのモーダルを開く
  const start = async () => {
    setChecked(true);
    if (rootsMissing) {
      return;
    }
    if (first) {
      setError(null);
      setConfirming(true);
      return;
    }
    await send(false);
  };

  const banner = bannerOf(error);

  return {
    scope,
    changeScope: setScope,
    // プロジェクトの元の動画（範囲で選ぶ一覧）
    rootVideos,
    // 公開の確かめに出す載せる範囲の文
    scopeText: scopeTextOf(scope, pickedTitles),
    roots,
    toggleRoot,
    rootsError: checked && rootsMissing ? rootsRuleText : undefined,
    viewer,
    changeViewer: setViewer,
    first,
    actionLabel: first ? "公開する" : "反映する",
    // 公開ページがあって、まだ載っていない動画があるときに知らせる
    pendingCount: first ? 0 : publication.pendingCount,
    // 公開をやめている間は、公開する・反映するを押せない（設計書の許可状態）
    startDisabled: publication.state === "stopping",
    start,
    confirming,
    confirm: () => send(false),
    cancelConfirm: () => {
      setConfirming(false);
    },
    // 合言葉を作り直す。公開ページがあるときだけで、作り直すと前の合言葉では開けなくなる
    canRenewPassphrase: viewer === "passphrase" && publication.hasPassphrase && !first,
    renewPassphrase: () => send(true),
    passphrase,
    copyPassphrase: () => (passphrase === null ? Promise.resolve() : copy(passphrase, "合言葉をコピーしました")),
    copyLink: () => copy(publication.pageUrl, "リンクをコピーしました"),
    dismissPassphrase: () => {
      setPassphrase(null);
    },
    banner,
    pending: mutation.isPending,
  };
}
