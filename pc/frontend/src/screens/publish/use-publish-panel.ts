import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Browser } from "@wailsio/runtime";
import { showToast } from "@learning-tree/ui/components/toast";
import type { PublicationResponse } from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import { errorCode, errorCurrentState, errorMessage } from "../../error-messages";
import type { ErrorText } from "../../error-messages";
import { usePublishPublicationMutation } from "../../queries/publication";
import { videoListQueryOptions } from "../../queries/video";
import { publicationBadge, showsPageLink } from "./publication-state";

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

// 外のブラウザーで開く。開けなければ知らせで伝える
async function openPage(url: string) {
  try {
    await Browser.OpenURL(url);
  } catch {
    showToast({ message: "公開ページを開けませんでした。リンクをコピーしてブラウザーで開いてください" });
  }
}

// 公開の確かめに出す載せる範囲の文。すべての動画なら、完了した動画（作成中は載らない）の本数を添える
function scopeTextOf(scope: string, pickedTitles: string[], readyCount: number): string {
  return scope === "all" ? `すべての動画(${readyCount}本)` : `${pickedTitles.join("、")} とその派生`;
}

// 準備中・反映中に範囲・見られる人・合言葉を変えて断られたとき（STATE_CONFLICT）の文。中核は始め直さずに断る
// （人が決めた（2026-12-09、PR #253 の質問で答えた））
const inProgressText: ErrorText = {
  title: "公開の処理が終わるまで、設定を変えられません。",
  description: "今の設定で公開の処理を進めています。終わってから、変えた設定で「反映する」を押してください。",
};

// 送る範囲・選んだ元の動画（順は見ない）・見られる人が、公開の今の設定と違うか
function settingsDiffer(publication: PublicationResponse, scope: string, roots: string[], viewer: string): boolean {
  if (scope !== publication.scope || viewer !== publication.viewer) {
    return true;
  }
  const current = publication.rootVideoIDs ?? [];
  return scope === "selected" && (roots.length !== current.length || roots.some((id) => !current.includes(id)));
}

function isInProgressConflict(error: unknown): boolean {
  const state = errorCurrentState(error);
  return errorCode(error) === "STATE_CONFLICT" && (state === "preparing" || state === "updating");
}

// 断られた理由の Banner の文。YOUTUBE_NOT_CONNECTED なら設定の YouTube への移り方も示す
function bannerOf(error: unknown, settingsChanged: boolean): (ErrorText & { toSettings: boolean }) | null {
  if (error === null) {
    return null;
  }
  const text = settingsChanged && isInProgressConflict(error) ? inProgressText : errorMessage(error);
  return { ...text, toSettings: errorCode(error) === "YOUTUBE_NOT_CONNECTED" };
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
// 「公開する」は確かめのモーダル（やめるに先に移る）の後に、「反映する」と合言葉の「作り直す」はすぐに送る（人が決めた（2026-12-09、PR #253 の質問で答えた））
export function usePublishPanel({ publication }: PublishPanelOptions) {
  const mutation = usePublishPublicationMutation();
  const videos = useQuery(videoListQueryOptions(publication.projectId));
  const [scope, setScope] = useState(publication.scope);
  const [roots, setRoots] = useState<string[]>(publication.rootVideoIDs ?? []);
  const [viewer, setViewer] = useState(publication.viewer);
  const [checked, setChecked] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<unknown>(null);
  // 断られた送りが、今の範囲・見られる人・合言葉を変えるものだったか（準備中・反映中の STATE_CONFLICT の文を選ぶ）
  const [sentChange, setSentChange] = useState(false);
  const [passphrase, setPassphrase] = useState<string | null>(null);

  const first = isFirstPublish(publication.state);
  const rootVideos = (videos.data ?? []).filter((video) => video.parentVideoId === null);
  const readyCount = (videos.data ?? []).filter((video) => video.state === "ready").length;
  const pickedTitles = rootVideos.filter((video) => roots.includes(video.id)).map((video) => video.title);
  const rootsMissing = scope === "selected" && roots.length === 0;

  const toggleRoot = (videoId: string) => {
    setRoots((current) => (current.includes(videoId) ? current.filter((id) => id !== videoId) : [...current, videoId]));
  };

  const send = async (renewPassphrase: boolean) => {
    setError(null);
    setSentChange(renewPassphrase || settingsDiffer(publication, scope, roots, viewer));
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

  const banner = bannerOf(error, sentChange);

  return {
    scope,
    changeScope: setScope,
    // プロジェクトの元の動画（範囲で選ぶ一覧）
    rootVideos,
    // 公開の確かめに出す載せる範囲の文
    scopeText: scopeTextOf(scope, pickedTitles, readyCount),
    // 完了した動画の本数（「すべての動画(N本)」）
    readyCount,
    roots,
    toggleRoot,
    rootsError: checked && rootsMissing ? rootsRuleText : undefined,
    viewer,
    changeViewer: setViewer,
    first,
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
    showLink: showsPageLink(publication.state, publication.pageUrl),
    copyLink: () => copy(publication.pageUrl, "リンクをコピーしました"),
    // 公開ページを外のブラウザーで開く（デザインの「公開ページで見る」）
    openPage: () => openPage(publication.pageUrl),
    // 札（状態の文と色）
    status: publicationBadge(publication.state, publication.pendingCount),
    dismissPassphrase: () => {
      setPassphrase(null);
    },
    banner,
    pending: mutation.isPending,
  };
}
