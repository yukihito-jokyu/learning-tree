import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { useQuery } from "@tanstack/react-query";
import { showToast } from "@learning-tree/ui/components/toast";
import { useUpdateVideoMutation, videoFixContentQueryOptions } from "../../queries/video-fix";
import { newClientRequestId } from "../request/request-fields";
import type { RequestBanner } from "../request/request-errors";
import { fieldValue, fixEdits, fixScenes } from "./video-fix-fields";
import { updateVideoFixDraft, useVideoFixDraft } from "./video-fix-draft";
import { saveAnswered, fixBanner } from "./video-fix-errors";
import type { FixAction } from "./video-fix-errors";

export type VideoFixOptions = {
  // 手直しする完了の動画
  video: { id: string; title: string };
  // 知らせの「キューを見る」で作成キューを開く
  openQueue: () => void;
};

// unsentEdits は、直した文から、送ったとき（sent）のままのものを除く
function unsentEdits(edits: Record<string, string>, sent: Record<string, string>): Record<string, string> {
  return Object.fromEntries(Object.entries(edits).filter(([key, value]) => sent[key] !== value));
}

// showSaved は、保存できたことを知らせる。ナレーションを直して声の作り直しを作成キューに入れたときは「キューを見る」を付ける
function showSaved(title: string, requestId: string | null, openQueue: () => void) {
  if (requestId === null) {
    showToast({ message: `「${title}」の手直しを保存しました` });
    return;
  }
  showToast({
    message: `「${title}」の手直しを保存し、声の作り直しを作成キューに入れました`,
    action: { label: "キューを見る", onClick: openQueue },
  });
}

// 手直しの画面の判断（ui.md の「スマホアプリ 手直し」。項目は「手直し（PCアプリ）」と同じで、モデルの選択は置かない）。
// PC から読んだ場面の文字とナレーションの文、直した文、欄の誤り、画面の上の帯、フォーカスの行き先を持つ。保存すると知らせて
// 読み直し、画面に残る（同じ節の「保存の答えで読み直す」）。誤りは、直したいことを頼んだときのものも、画面の上の帯に出して帯へ移る。
// 保存の client_request_id は答えが来るまで同じ値で送り直し、画面の外（video-fix-draft.ts）に持つ。直したいことを書いて頼む判断は
// use-video-instruct-fix.ts
export function useVideoFix({ video, openQueue }: VideoFixOptions) {
  const content = useQuery(videoFixContentQueryOptions(video.id));
  const mutation = useUpdateVideoMutation();
  const { saving, edits: drafts } = useVideoFixDraft(video.id);
  const [failure, setFailure] = useState<{ error: unknown; action: FixAction } | null>(null);
  const elements = useRef(new Map<string, HTMLElement>());
  const bannerElement = useRef<HTMLElement | null>(null);

  const scenes = fixScenes(content.data, drafts);
  const edits = fixEdits(content.data, drafts);

  // 誤りを帯に描いてから帯へ移り、読み上げに誤りの文を結ぶ（pc-implement の rules 10.10）
  const fail = (error: unknown, action: FixAction) => {
    flushSync(() => {
      setFailure({ error, action });
    });
    bannerElement.current?.focus();
  };

  const change = (key: string, value: string) => {
    setFailure(null);
    updateVideoFixDraft(video.id, (current) => ({
      ...current,
      edits: { ...current.edits, [key]: fieldValue(key, value) },
    }));
  };

  const fieldRef = (key: string) => (element: HTMLElement | null) => {
    if (element === null) {
      elements.current.delete(key);
      return;
    }
    elements.current.set(key, element);
  };

  // 空にした欄があれば、その欄へ移って true を返す
  const focusEmpty = () => {
    const empty = scenes.flatMap((scene) => scene.fields).find((field) => field.error !== undefined);
    if (empty === undefined) {
      return false;
    }
    elements.current.get(empty.key)?.focus();
    return true;
  };

  const keepSaving = (clientRequestId: string | null) => {
    updateVideoFixDraft(video.id, (current) => ({ ...current, saving: clientRequestId }));
  };

  // 保存する。空にした欄があれば送らずにその欄へ移る。直したところが無ければ送らない
  const save = async () => {
    const revision = content.data?.contentRevision;
    if (focusEmpty() || revision === undefined || edits.length === 0) {
      return;
    }
    setFailure(null);
    // 送ったときの直した文（答えが来たら、このときのままの文だけを空ける）
    const sent = drafts;
    const clientRequestId = saving ?? newClientRequestId();
    keepSaving(clientRequestId);
    let res;
    try {
      res = await mutation.mutateAsync({
        clientRequestId,
        videoId: video.id,
        expectedContentRevision: revision,
        edits,
      });
    } catch (error) {
      keepSaving(saveAnswered(error) ? null : clientRequestId);
      fail(error, "保存して");
      return;
    }
    keepSaving(null);
    // 読み直した中身は要素のハッシュが変わるので、保存した欄の直した文は使われなくなる。送ったときのままの文だけを空け、
    // 答えを待っている間に直した文（ほかの欄や、送った欄を直し続けたもの）は残す
    updateVideoFixDraft(video.id, (current) => ({ ...current, edits: unsentEdits(current.edits, sent) }));
    showSaved(video.title, res?.requestId ?? null, openQueue);
  };

  const banner: RequestBanner | undefined = failure === null ? undefined : fixBanner(failure.error, failure.action);

  return {
    status: content.status,
    loadError: content.error,
    retry: () => {
      void content.refetch();
    },
    scenes,
    change,
    fieldRef,
    // 保存していない直しがあるか（あれば指示での手直しを頼めない）
    unsaved: edits.length > 0,
    saving: mutation.isPending,
    save,
    banner,
    bannerRef: (element: HTMLElement | null) => {
      bannerElement.current = element;
    },
    // 指示での手直しを頼み始めたときに前の帯を消し、断られたときに帯に出す（use-video-instruct-fix.ts から呼ぶ）
    clearFailure: () => {
      setFailure(null);
    },
    failRequest: (error: unknown) => {
      fail(error, "頼んで");
    },
  };
}
