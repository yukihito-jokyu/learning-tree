import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { showToast } from "@learning-tree/ui/components/toast";
import type {
  VideoEditRequest,
  VideoFixElementResponse,
  VideoFixSceneResponse,
  VideoResponse,
} from "../../../bindings/github.com/yukihito-jokyu/learning-tree/pc/internal/adapter/wails";
import type { ErrorText } from "../../error-messages";
import { errorCode, errorCurrentState, errorMessage } from "../../error-messages";
import { useUpdateVideoMutation, videoFixContentQueryOptions } from "../../queries/video";

// 直した文を空にしたときに、その欄の下に出す文（ui.md の「手直し（PCアプリ）」の「直した文は空にできない」）
export const emptyRuleText = "空にはできません。1文字以上入れてください。";
// ナレーションを直した場面に出す文（ui.md の「手直し（PCアプリ）」の表示状態）
export const remakeVoiceText = "保存すると声を作り直します";

// 動画を直す操作（保存する・頼む）。誤りの文の「もう一度〜」に入れる
export type FixAction = "保存して" | "頼んで";

// ui.md の「手直し（PCアプリ）」の保存結果で、この画面だけの文にする誤り
function fixErrorTexts(action: FixAction): Record<string, ErrorText> {
  return {
    REVISION_CONFLICT: {
      title: "動画が変わりました。",
      description: "新しい内容を読み直しました。確かめてから、もう一度保存してください。",
    },
    STATE_CONFLICT: {
      title: "この動画の依頼が進んでいます。",
      description: `依頼が終わってから、もう一度${action}ください。`,
    },
  };
}

// 前の声の作り直しの写しが残って断られたときの文（STATE_CONFLICT の currentState が写しの依頼の状態）。待っても抜けられないので、
// 抜ける道を示す。失敗した依頼は「もう一度試す」でも抜けられる（人が決めた（2026-12-08、PR #220 の質問で答えた））
function leftBackupTexts(action: FixAction): Record<string, ErrorText> {
  return {
    failed: {
      title: "前の声の作り直しを戻せていません。",
      description:
        "PCアプリを開き直すと、作り直す前の動画に戻します。キューの失敗した依頼の「もう一度試す」で作り直すこともできます。",
    },
    canceled: {
      title: "前の声の作り直しを戻せていません。",
      description: `PCアプリを開き直すと、作り直す前の動画に戻します。戻してから、もう一度${action}ください。`,
    },
  };
}

// fixBannerText は、手直しの保存か指示での手直しを頼んだときの誤りに出す文を返す。action は文の「もう一度〜」に入れる操作
export function fixBannerText(error: unknown, action: FixAction = "保存して"): ErrorText {
  const code = errorCode(error);
  if (code === "STATE_CONFLICT") {
    const state = errorCurrentState(error);
    const left = state === undefined ? undefined : leftBackupTexts(action)[state];
    if (left !== undefined) {
      return left;
    }
  }
  return (code === undefined ? undefined : fixErrorTexts(action)[code]) ?? errorMessage(error);
}

const kindLabels: Record<string, string> = { text: "文字", code: "コード", narration: "ナレーション" };

export type VideoFixOptions = {
  // 手直しする完了の動画
  video: VideoResponse;
  // 保存した後と、やめたときに呼ぶ
  onClose: () => void;
  // 保存した後に呼ぶ（再生の枠の HTML を読み直す）
  onSaved: (videoId: string) => void;
};

// 1つの欄。key は直した文を持つ名前（場面と種類と要素の ID。要素の ID は文のハッシュを含むので、文が変われば別の欄になる）
export type FixField = {
  key: string;
  label: string;
  // 複数行で直すか（コード）
  multiline: boolean;
  value: string;
  error: string | undefined;
};

export type FixScene = {
  sceneId: string;
  label: string;
  // ナレーションの文を直したか（「保存すると声を作り直します」を出す）
  remakesVoice: boolean;
  fields: FixField[];
};

type Target = VideoEditRequest["target"];

function fieldKey(sceneId: string, target: Target, elementId: string): string {
  return `${sceneId}\u0000${target}\u0000${elementId}`;
}

// 場面の欄を、文字（コードを含む）・ナレーションの順に並べ、種類ごとに 1 から番号を付ける
function sceneElements(scene: VideoFixSceneResponse): Array<{ target: Target; element: VideoFixElementResponse }> {
  return [
    ...(scene.texts ?? []).map((element) => ({ target: "text" as const, element })),
    ...(scene.narrations ?? []).map((element) => ({ target: "narration" as const, element })),
  ];
}

// 画面で直す判断（ui.md の「手直し（PCアプリ）」）。中核から読んだ場面の文字とナレーションの文、直した文、欄の誤り、
// Banner の誤り、フォーカスの行き先を持つ。開くと最初の場面の文字へ移る。直した文が空なら送らずにその欄へ移る。
// 保存すると Toast で示し、再生の枠を読み直させて閉じる。ナレーションを直したときは、声の作り直しを作成キューに入れたことも示す
export function useVideoFix({ video, onClose, onSaved }: VideoFixOptions) {
  const content = useQuery(videoFixContentQueryOptions(video.id));
  const mutation = useUpdateVideoMutation();
  const navigate = useNavigate();
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const [error, setError] = useState<unknown>(null);
  const elements = useRef(new Map<string, HTMLElement>());
  const focusedFirst = useRef(false);

  const scenes: FixScene[] = (content.data?.scenes ?? []).map((scene, sceneIndex) => {
    const counts: Record<string, number> = {};
    let remakesVoice = false;
    const fields = sceneElements(scene).map(({ target, element }) => {
      const key = fieldKey(scene.sceneId, target, element.elementId);
      const value = drafts[key] ?? element.value;
      const changed = value !== element.value;
      if (changed && target === "narration") {
        remakesVoice = true;
      }
      counts[element.kind] = (counts[element.kind] ?? 0) + 1;
      return {
        key,
        label: `${kindLabels[element.kind] ?? element.kind} ${String(counts[element.kind])}`,
        multiline: element.kind === "code",
        value,
        error: changed && value.trim() === "" ? emptyRuleText : undefined,
      };
    });
    return { sceneId: scene.sceneId, label: `場面 ${String(sceneIndex + 1)}`, remakesVoice, fields };
  });

  const edits: VideoEditRequest[] = (content.data?.scenes ?? []).flatMap((scene) =>
    sceneElements(scene).flatMap(({ target, element }) => {
      const value = drafts[fieldKey(scene.sceneId, target, element.elementId)];
      return value === undefined || value === element.value
        ? []
        : [{ sceneId: scene.sceneId, target, elementId: element.elementId, value }];
    }),
  );

  const change = (key: string, value: string) => {
    setError(null);
    setDrafts((current) => ({ ...current, [key]: value }));
  };

  // 欄に付ける ref。最初の場面の最初の欄（文字が無ければナレーション）には、付いたときに1回だけフォーカスを移す
  // （中身は開いた後に届くので、showModal の autofocus では移らない）
  const fieldRef = (key: string) => (element: HTMLElement | null) => {
    if (element === null) {
      elements.current.delete(key);
      return;
    }
    elements.current.set(key, element);
    if (!focusedFirst.current && key === scenes[0]?.fields[0]?.key) {
      focusedFirst.current = true;
      element.focus();
    }
  };

  // 送る。form の既定の送信を止めるのは部品。直したところが無ければ送らずに閉じる
  const submit = async () => {
    const empty = scenes.flatMap((scene) => scene.fields).find((field) => field.error !== undefined);
    if (empty !== undefined) {
      elements.current.get(empty.key)?.focus();
      return;
    }
    if (content.data === undefined) {
      return;
    }
    if (edits.length === 0) {
      onClose();
      return;
    }
    setError(null);
    try {
      const res = await mutation.mutateAsync({
        videoId: video.id,
        expectedContentRevision: content.data.contentRevision,
        edits,
      });
      if (res === null || res.requestId === null) {
        showToast({ message: `「${video.title}」の手直しを保存しました` });
      } else {
        showToast({
          message: `「${video.title}」の手直しを保存し、声の作り直しを作成キューに入れました`,
          action: {
            label: "キューを見る",
            onClick: () => {
              void navigate({ to: "/queue" });
            },
          },
        });
      }
      onSaved(video.id);
      onClose();
    } catch (error_) {
      flushSync(() => {
        setError(error_);
      });
    }
  };

  const bannerText = error === null ? null : fixBannerText(error);

  return {
    status: content.status,
    loadErrorText: content.error === null ? null : errorMessage(content.error),
    retry: () => {
      void content.refetch();
    },
    scenes,
    change,
    fieldRef,
    bannerText,
    // 保存していない直しがあるか（あれば指示での手直しを頼めない）
    unsaved: edits.length > 0,
    pending: mutation.isPending,
    submit,
  };
}
